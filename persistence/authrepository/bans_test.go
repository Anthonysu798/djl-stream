package authrepository

import (
	"testing"

	"github.com/Anthonysu798/djl-stream/services/datastore"
)

func TestBansFromTheOwnChat(t *testing.T) {
	ds, err := datastore.SetupPersistence(":memory:", t.TempDir())
	if err != nil {
		t.Fatalf("SetupPersistence: %v", err)
	}
	defer ds.DB.Close() //nolint
	repository := New(ds)

	const address = "203.0.113.7"
	expect := func(when string, banned, everywhere bool) {
		t.Helper()
		got, err := repository.IsIPAddressBanned(address)
		if err != nil || got != banned {
			t.Errorf("%s: banned %v, %v", when, got, err)
		}
		if got, err = repository.IsIPAddressBannedEverywhere(address); err != nil || got != everywhere {
			t.Errorf("%s: banned everywhere %v, %v", when, got, err)
		}
	}
	steps := []struct {
		when       string
		ban        func(address, note string) error
		everywhere bool
	}{
		{"from the own chat", repository.BanIPAddressFromOwnChat, false},
		{"from the own chat again", repository.BanIPAddressFromOwnChat, false},
		{"then from everywhere", repository.BanIPAddress, true},
		{"and from the own chat once more", repository.BanIPAddressFromOwnChat, true},
	}
	expect("at first", false, false)
	for _, step := range steps {
		if err := step.ban(address, step.when); err != nil {
			t.Fatalf("%s: %v", step.when, err)
		}
		expect(step.when, true, step.everywhere)
	}
	if err := repository.RemoveIPAddressBan(address); err != nil {
		t.Fatal(err)
	}
	expect("after it was lifted", false, false)
}

func TestBanIPAddressValidatesAddress(t *testing.T) {
	ds, err := datastore.SetupPersistence(":memory:", t.TempDir())
	if err != nil {
		t.Fatalf("SetupPersistence: %v", err)
	}
	defer ds.DB.Close() //nolint

	repository := New(ds)

	for _, address := range []string{"not-an-ip", "", "127.0.0.1:8080"} {
		t.Run("rejects "+address, func(t *testing.T) {
			if err := repository.BanIPAddress(address, "test"); err == nil {
				t.Errorf("BanIPAddress(%q) succeeded, want error", address)
			}
		})
	}

	for _, address := range []string{"127.0.0.1", "2001:db8::1"} {
		t.Run("accepts "+address, func(t *testing.T) {
			if err := repository.BanIPAddress(address, "test"); err != nil {
				t.Errorf("BanIPAddress(%q): %v", address, err)
			}
		})
	}
}
