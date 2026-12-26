package channelrepository

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Anthonysu798/djl-stream/models"
	"github.com/Anthonysu798/djl-stream/persistence/accountrepository"
	"github.com/Anthonysu798/djl-stream/services/datastore"
	"github.com/Anthonysu798/djl-stream/utils"
)

// Triggers keep on a channel what lists need, whoever changes it.
func TestTriggers(t *testing.T) {
	dir := t.TempDir()
	open := func(name string) *datastore.Datastore {
		ds, err := datastore.SetupPersistence(filepath.Join(dir, name), dir)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { ds.DB.Close() })
		return ds
	}
	ds := open("test.db")
	people := map[string]*models.Account{}
	for _, name := range []string{"anna", "bob", "cleo"} {
		account, err := accountrepository.New(ds).Create(accountrepository.NewAccount{Username: name, Email: name, EmailKey: name})
		if err != nil {
			t.Fatal(err)
		}
		people[name] = account
	}
	anna, err := New(ds).ByHandle("anna")
	if err != nil {
		t.Fatal(err)
	}
	expect := func(what string, ds *datastore.Datastore, listed, followers int) {
		t.Helper()
		ids, err := New(ds).Listed(Filter{}, 10)
		channel, err2 := New(ds).ByID(anna.ID)
		if err != nil || err2 != nil || len(ids) != listed || channel.Followers != followers {
			t.Errorf("%s: %d channels and %d followers, want %d and %d, %v, %v", what, len(ids), channel.Followers, listed, followers, err, err2)
		}
	}
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	expect("new", ds, 3, 0)
	for _, name := range []string{"bob", "bob", "cleo"} {
		_, err := New(ds).Follow(people[name].ID, anna.ID, time.Now())
		check(err)
	}
	expect("followed", ds, 3, 2)
	_, err = New(ds).Unfollow(people["bob"].ID, anna.ID)
	check(err)
	expect("unfollowed", ds, 3, 1)
	check(accountrepository.New(ds).Suspend(people["bob"], "spam"))
	expect("suspended", ds, 2, 1)

	// A backup has the numbers and goes on counting.
	utils.Backup(ds.DB, filepath.Join(dir, "copy.bak"))
	check(utils.Restore(filepath.Join(dir, "copy.bak"), filepath.Join(dir, "copy.db")))
	restored := open("copy.db")
	expect("in a backup", restored, 2, 1)
	_, err = New(restored).Follow(people["bob"].ID, anna.ID, time.Now())
	check(err)
	check(accountrepository.New(restored).Restore(people["bob"].ID))
	expect("after a backup", restored, 3, 2)
	check(accountrepository.New(restored).Suspend(people["bob"], "spam"))
	check(accountrepository.New(restored).Suspend(people["bob"], "spam again"))
	expect("a follower is suspended", restored, 2, 1)
	_, err = New(restored).Unfollow(people["bob"].ID, anna.ID)
	check(err)
	expect("and is gone", restored, 2, 1)

	_, err = accountrepository.New(ds).Delete(people["cleo"])
	check(err)
	expect("deleted", ds, 1, 0)
}
