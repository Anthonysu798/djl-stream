// Package channelrepository stores channels, categories, follows, moderators,
// bans and reports.
package channelrepository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	log "github.com/sirupsen/logrus"

	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

// Repository stores channels.
type Repository struct {
	datastore *datastore.Datastore
}

// New returns a Repository.
func New(ds *datastore.Datastore) *Repository {
	return &Repository{datastore: ds}
}

// Filter picks channels. An empty field picks all.
type Filter struct {
	CategoryID string
	// Language is a language tag. A plain language includes its variants.
	Language string
}

// Details are what the owner of a channel says about it.
type Details struct {
	Title      string
	CategoryID string
	Language   string
	Tags       []string
	Mature     bool
	// SearchEngines is nil to leave it as it is.
	SearchEngines *bool
}

// Profile is what the owner of a channel says about themselves.
type Profile struct {
	Bio    string
	Links  []models.SocialHandle
	Banner string
}

// Searchable is what a search looks through. Everything is in lower case.
type Searchable struct {
	ID     string
	Handle string
	// Tags has a line break before each tag.
	Tags string
}

// ByID returns models.ErrChannelNotFound when there is none.
func (r *Repository) ByID(id string) (*models.Channel, error) {
	return found(r.datastore.GetQueries().GetChannelByID(context.Background(), id))
}

// ByHandle does not mind upper and lower case.
func (r *Repository) ByHandle(handle string) (*models.Channel, error) {
	return found(r.datastore.GetQueries().GetChannelByHandle(context.Background(), strings.ToLower(handle)))
}

// ByAccountID finds the channel of an account.
func (r *Repository) ByAccountID(accountID string) (*models.Channel, error) {
	return found(r.datastore.GetQueries().GetChannelByAccountID(context.Background(), accountID))
}

// ByStreamKeyHash finds a channel by the SHA-256 of its stream key.
func (r *Repository) ByStreamKeyHash(hash string) (*models.Channel, error) {
	return found(r.datastore.GetQueries().GetChannelByStreamKeyHash(context.Background(), hash))
}

// ByIDs returns the channels that exist, in no particular order.
func (r *Repository) ByIDs(ids []string) ([]models.Channel, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	rows, err := r.datastore.GetQueries().GetChannelsByID(context.Background(), ids)
	return toChannels(rows), err
}

// Listed returns the ids of the channels that match and are not suspended, the
// ones that were live last first. It reads no more than it returns, however many
// channels there are.
func (r *Repository) Listed(filter Filter, limit int) ([]string, error) {
	ctx, queries, count := context.Background(), r.datastore.GetQueries(), int64(limit)
	category, language := filter.CategoryID, filter.Language
	isExact := baseOf(language) != language
	switch {
	case category == "" && language == "":
		return queries.GetListedChannels(ctx, count)
	case language == "":
		return queries.GetListedChannelsOfCategory(ctx, db.GetListedChannelsOfCategoryParams{CategoryID: category, Limit: count})
	case category == "" && isExact:
		return queries.GetListedChannelsInLanguage(ctx, db.GetListedChannelsInLanguageParams{Language: language, Limit: count})
	case category == "":
		return queries.GetListedChannelsInAnyVariant(ctx, db.GetListedChannelsInAnyVariantParams{LanguageBase: language, Limit: count})
	case isExact:
		return queries.GetListedChannelsOfCategoryInLanguage(ctx, db.GetListedChannelsOfCategoryInLanguageParams{CategoryID: category, Language: language, Limit: count})
	default:
		return queries.GetListedChannelsOfCategoryInAnyVariant(ctx, db.GetListedChannelsOfCategoryInAnyVariantParams{CategoryID: category, LanguageBase: language, Limit: count})
	}
}

// LastLive is when a channel was live.
type LastLive struct {
	Handle     string
	LastLiveAt time.Time
}

// ForSearchEngines returns the channels that search engines may show and that
// were live since then, the latest first.
func (r *Repository) ForSearchEngines(since time.Time, limit int) ([]LastLive, error) {
	rows, err := r.datastore.GetQueries().GetChannelsForSearchEngines(context.Background(), db.GetChannelsForSearchEnginesParams{
		Since:      toNullTime(&since),
		MaxResults: int64(limit),
	})
	channels := make([]LastLive, 0, len(rows))
	for _, row := range rows {
		channels = append(channels, LastLive{Handle: row.Username, LastLiveAt: row.LastLiveAt.Time})
	}
	return channels, err
}

// Matches is what Listed does, for a channel at hand.
func (f Filter) Matches(channel *models.Channel) bool {
	if f.CategoryID != "" && (channel.Category == nil || channel.Category.ID != f.CategoryID) {
		return false
	}
	return f.Language == "" || channel.Language == f.Language || baseOf(channel.Language) == f.Language
}

// baseOf returns a language tag without script and region.
func baseOf(language string) string {
	base, _, _ := strings.Cut(language, "-")
	return base
}

// Searchable returns what to search in for the channels that were live last,
// the latest first.
func (r *Repository) Searchable(limit int) ([]Searchable, error) {
	rows, err := r.datastore.GetQueries().GetSearchableChannels(context.Background(), int64(limit))
	channels := make([]Searchable, 0, len(rows))
	for _, row := range rows {
		channels = append(channels, Searchable{ID: row.ID, Handle: row.UsernameKey, Tags: row.TagsKey})
	}
	return channels, err
}

// ByHandlePrefix returns channels whose handle starts with a text in lower case,
// in the order of the alphabet. That puts the handle itself first.
func (r *Repository) ByHandlePrefix(text string, limit int) ([]Searchable, error) {
	rows, err := r.datastore.GetQueries().GetChannelsByHandleRange(context.Background(), db.GetChannelsByHandleRangeParams{
		First: text,
		// Comes after everything that a handle can go on with.
		After:      text + "\x7f",
		MaxResults: int64(limit),
	})
	channels := make([]Searchable, 0, len(rows))
	for _, row := range rows {
		channels = append(channels, Searchable{ID: row.ID, Handle: row.UsernameKey})
	}
	return channels, err
}

// Profile returns what the page of a channel says about its owner.
func (r *Repository) Profile(accountID string) (Profile, error) {
	row, err := r.datastore.GetQueries().GetChannelProfile(context.Background(), accountID)
	if errors.Is(err, sql.ErrNoRows) {
		return Profile{}, models.ErrAccountNotFound
	}
	if err != nil {
		return Profile{}, err
	}
	profile := Profile{Bio: row.Bio, Banner: row.Banner}
	decode(row.Links, &profile.Links, "links", accountID)
	return profile, nil
}

// SetDetails saves what the owner says about a channel.
func (r *Repository) SetDetails(channelID string, details Details) error {
	tags, err := encodeTags(details.Tags)
	if err != nil {
		return err
	}
	return r.change(func(queries *db.Queries) (int64, error) {
		return queries.UpdateChannelDetails(context.Background(), db.UpdateChannelDetailsParams{
			Title:         details.Title,
			CategoryID:    details.CategoryID,
			Language:      details.Language,
			LanguageBase:  baseOf(details.Language),
			Tags:          tags,
			TagsKey:       tagsKey(details.Tags),
			Mature:        details.Mature,
			SearchEngines: toNullBool(details.SearchEngines),
			ID:            channelID,
		})
	})
}

// SetChatSettings saves the chat rules of a channel.
func (r *Repository) SetChatSettings(channelID string, settings models.ChatSettings) error {
	encoded, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	return r.change(func(queries *db.Queries) (int64, error) {
		return queries.UpdateChannelChatSettings(context.Background(), db.UpdateChannelChatSettingsParams{
			ChatSettings: string(encoded),
			ID:           channelID,
		})
	})
}

// StreamKey returns the stream key of a channel.
func (r *Repository) StreamKey(channelID string) (string, error) {
	key, err := r.datastore.GetQueries().GetChannelStreamKey(context.Background(), channelID)
	if errors.Is(err, sql.ErrNoRows) {
		return "", models.ErrChannelNotFound
	}
	return key, err
}

// SetStreamKey replaces the stream key of a channel. hash is its SHA-256.
func (r *Repository) SetStreamKey(channelID, key, hash string) error {
	return r.change(func(queries *db.Queries) (int64, error) {
		return queries.UpdateChannelStreamKey(context.Background(), db.UpdateChannelStreamKeyParams{
			StreamKey:     key,
			StreamKeyHash: hash,
			ID:            channelID,
		})
	})
}

// change runs one statement that has to change a channel.
func (r *Repository) change(statement func(*db.Queries) (int64, error)) error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	changed, err := statement(r.datastore.GetQueries())
	if err == nil && changed == 0 {
		return models.ErrChannelNotFound
	}
	return err
}

// transaction runs statements that belong together. They must use nothing but
// the queries they are given, because the database has one connection.
func (r *Repository) transaction(statements func(*db.Queries) error) error {
	r.datastore.DbLock.Lock()
	defer r.datastore.DbLock.Unlock()
	tx, err := r.datastore.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck
	if err := statements(r.datastore.GetQueries().WithTx(tx)); err != nil {
		return err
	}
	return tx.Commit()
}

func found(row db.ChannelDetail, err error) (*models.Channel, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return nil, models.ErrChannelNotFound
	}
	if err != nil {
		return nil, err
	}
	channel := toChannel(row)
	return &channel, nil
}

func toChannels(rows []db.ChannelDetail) []models.Channel {
	channels := make([]models.Channel, 0, len(rows))
	for _, row := range rows {
		channels = append(channels, toChannel(row))
	}
	return channels
}

func toChannel(row db.ChannelDetail) models.Channel {
	channel := models.Channel{
		ID:            row.ID,
		AccountID:     row.AccountID,
		OwnerUserID:   row.UserID,
		Handle:        row.Username,
		Avatar:        row.Avatar,
		Title:         row.Title,
		Language:      row.Language,
		Tags:          []string{},
		Mature:        row.Mature,
		SearchEngines: row.SearchEngines,
		Chat:          models.DefaultChatSettings(),
		Followers:     int(row.Followers),
		LastLiveAt:    toTime(row.LastLiveAt),
		CreatedAt:     row.CreatedAt,
		Suspended:     row.SuspendedAt.Valid,
		EmailVerified: row.EmailVerifiedAt.Valid,
	}
	if row.CategoryID != "" {
		channel.Category = &models.Category{ID: row.CategoryID, Slug: row.CategorySlug, Name: row.CategoryName}
	}
	decode(row.Tags, &channel.Tags, "tags", row.ID)
	// What the owner has not set keeps its default.
	decode(row.ChatSettings, &channel.Chat, "chat settings", row.ID)
	return channel
}

// decode reads a column with JSON. One that can't be read is as good as empty,
// so that the rest of the channel still works.
func decode(column string, value any, what, id string) {
	if err := json.Unmarshal([]byte(column), value); err != nil {
		log.Errorf("unable to read the %s of %s: %v", what, id, err)
	}
}

func encodeTags(tags []string) (string, error) {
	if tags == nil {
		tags = []string{}
	}
	encoded, err := json.Marshal(tags)
	return string(encoded), err
}

// tagsKey is what the search looks in.
func tagsKey(tags []string) string {
	key := strings.Builder{}
	for _, tag := range tags {
		key.WriteString("\n" + strings.ToLower(tag))
	}
	return key.String()
}

func toTime(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	return &value.Time
}

func toNullBool(value *bool) sql.NullBool {
	if value == nil {
		return sql.NullBool{}
	}
	return sql.NullBool{Bool: *value, Valid: true}
}

func toNullTime(value *time.Time) sql.NullTime {
	if value == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: value.UTC(), Valid: true}
}
