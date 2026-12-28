package announcementrepository

import (
	"context"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/db"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/services/datastore"
)

// The operator can resume an old announcement in the moment that its list is
// about to be deleted.
func TestListOfAResumedAnnouncementStays(t *testing.T) {
	ds, err := datastore.SetupPersistence(":memory:", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ds.DB.SetMaxOpenConns(1)
	accounts := accountrepository.New(ds)
	account, err := accounts.Create(accountrepository.NewAccount{Username: "ann", Email: "ann@example.org", EmailKey: "ann@example.org", PasswordHash: "-"})
	if err != nil {
		t.Fatal(err)
	}
	if err := accounts.SetEmail(account.ID, "ann@example.org", "ann@example.org", true); err != nil {
		t.Fatal(err)
	}
	repository := New(ds)
	announcement, err := repository.Add(Draft{Subject: "New terms", Body: "They change.", PerHour: 60, PerDay: 50})
	if err != nil {
		t.Fatal(err)
	}

	keep := func() int64 {
		t.Helper()
		kept, err := ds.GetQueries().KeepAnnouncementTotals(context.Background(), db.KeepAnnouncementTotalsParams{ListDeletedAt: toNullTime(time.Now()), ID: announcement.ID})
		if err != nil {
			t.Fatal(err)
		}
		return kept
	}
	if keep() != 0 {
		t.Error("the list of one that is being sent would be deleted")
	}
	if err := repository.Stop(announcement.ID, ""); err != nil {
		t.Fatal(err)
	}
	if keep() != 1 || keep() != 0 {
		t.Error("the list of one that was stopped has to be deleted once")
	}
}
