package channelrepository

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

// explainer runs queries and keeps the plan of the latest one.
type explainer struct {
	*sql.DB
	t    *testing.T
	plan string
}

func (e *explainer) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	e.explain(query, args)
	return e.DB.QueryContext(ctx, query, args...)
}

func (e *explainer) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	e.explain(query, args)
	return e.DB.QueryRowContext(ctx, query, args...)
}

func (e *explainer) explain(query string, args []any) {
	e.t.Helper()
	rows, err := e.DB.Query("EXPLAIN QUERY PLAN "+query, args...)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var steps []string
	for rows.Next() {
		var id, parent, unused int
		var step string
		if err := rows.Scan(&id, &parent, &unused, &step); err != nil {
			e.t.Fatal(err)
		}
		steps = append(steps, step)
	}
	if err := rows.Err(); err != nil {
		e.t.Fatal(err)
	}
	e.plan = strings.Join(steps, "\n")
}

// The questions that every visitor, stream or chat message asks must not get
// slower with the number of channels.
func TestHotQueriesUseIndexes(t *testing.T) {
	dir := t.TempDir()
	ds, err := datastore.SetupPersistence(filepath.Join(dir, "test.db"), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer ds.DB.Close()
	e := &explainer{DB: ds.DB, t: t}
	q := db.New(e)
	ctx := context.Background()
	now := time.Now().UTC()

	for name, ask := range map[string]func() error{
		"by id":      func() error { _, err := q.GetChannelByID(ctx, "x"); return err },
		"by handle":  func() error { _, err := q.GetChannelByHandle(ctx, "x"); return err },
		"by account": func() error { _, err := q.GetChannelByAccountID(ctx, "x"); return err },
		"by key":     func() error { _, err := q.GetChannelByStreamKeyHash(ctx, "x"); return err },
		"live ones":  func() error { _, err := q.GetChannelsByID(ctx, []string{"x", "y"}); return err },
		"all":        func() error { _, err := q.GetListedChannels(ctx, 60); return err },
		"all of a category": func() error {
			_, err := q.GetListedChannelsOfCategory(ctx, db.GetListedChannelsOfCategoryParams{CategoryID: "x", Limit: 60})
			return err
		},
		"all in a language": func() error {
			_, err := q.GetListedChannelsInLanguage(ctx, db.GetListedChannelsInLanguageParams{Language: "pt-BR", Limit: 60})
			return err
		},
		"all in any variant": func() error {
			_, err := q.GetListedChannelsInAnyVariant(ctx, db.GetListedChannelsInAnyVariantParams{LanguageBase: "pt", Limit: 60})
			return err
		},
		"all of a category in a language": func() error {
			_, err := q.GetListedChannelsOfCategoryInLanguage(ctx, db.GetListedChannelsOfCategoryInLanguageParams{CategoryID: "x", Language: "pt-BR", Limit: 60})
			return err
		},
		"all of a category in any variant": func() error {
			_, err := q.GetListedChannelsOfCategoryInAnyVariant(ctx, db.GetListedChannelsOfCategoryInAnyVariantParams{CategoryID: "x", LanguageBase: "pt", Limit: 60})
			return err
		},
		"for search engines": func() error {
			_, err := q.GetChannelsForSearchEngines(ctx, db.GetChannelsForSearchEnginesParams{Since: toNullTime(&now), MaxResults: 1000})
			return err
		},
		"searchable": func() error { _, err := q.GetSearchableChannels(ctx, 60); return err },
		"handles": func() error {
			_, err := q.GetChannelsByHandleRange(ctx, db.GetChannelsByHandleRangeParams{First: "an", After: "an\x7f", MaxResults: 20})
			return err
		},
		"chat user": func() error { _, err := q.GetMemberIDByUserID(ctx, "x"); return err },
		"member": func() error {
			_, err := q.GetChannelMember(ctx, db.GetChannelMemberParams{ChannelID: "x", AccountID: "y"})
			return err
		},
		"follower count": func() error { _, err := q.CountChannelFollowers(ctx, "x"); return err },
		"followers": func() error {
			_, err := q.GetChannelFollowers(ctx, db.GetChannelFollowersParams{ChannelID: "x", Limit: 30})
			return err
		},
		"new followers": func() error {
			_, err := q.CountNewChannelFollowersPerDay(ctx, db.CountNewChannelFollowersPerDayParams{ChannelID: "x", CreatedAt: now})
			return err
		},
		"followed": func() error {
			_, err := q.GetFollowedChannels(ctx, db.GetFollowedChannelsParams{AccountID: "x", Limit: 100})
			return err
		},
		"bans": func() error {
			_, err := q.GetChannelBans(ctx, db.GetChannelBansParams{ChannelID: "x", ExpiresAt: toNullTime(&now), Limit: 30})
			return err
		},
		"level": func() error { _, err := q.GetAccountLevel(ctx, "x"); return err },
		"earned": func() error {
			_, err := q.GetXPOfSource(ctx, db.GetXPOfSourceParams{AccountID: "x", Day: "2026-01-01", Source: "chat"})
			return err
		},
	} {
		if err := ask(); err != nil && err != sql.ErrNoRows {
			t.Errorf("%s: %v", name, err)
		}
		for step := range strings.SplitSeq(e.plan, "\n") {
			// Everything may be walked only along an index that is in order, up
			// to the limit. named is what a subquery has found.
			isListed := step == "SCAN channels USING COVERING INDEX channels_listed" || step == "SCAN channels USING INDEX channels_listed"
			if strings.HasPrefix(step, "SCAN") && !isListed && step != "SCAN named" {
				t.Errorf("%s reads everything:\n%s", name, e.plan)
			}
		}
		isList := strings.HasPrefix(name, "all")
		if isList && !strings.Contains(e.plan, "COVERING INDEX channels_listed") {
			t.Errorf("%s reads more than an index:\n%s", name, e.plan)
		}
		if (isList || name == "searchable" || name == "for search engines") && strings.Contains(e.plan, "TEMP B-TREE") {
			t.Errorf("%s sorts everything:\n%s", name, e.plan)
		}
	}
}
