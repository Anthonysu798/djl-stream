package utils

import (
	"database/sql"
	"errors"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

func TestStatements(t *testing.T) {
	for _, want := range [][]string{
		{},
		{"SELECT 1"},
		{"SELECT 1;", "\nSELECT 2;", " SELECT 3"},
		{"INSERT INTO a VALUES('one; two');", "\nCOMMIT;"},
		{"INSERT INTO a VALUES('it''s; here', '');", "COMMIT;"},
		{"INSERT INTO a VALUES('-- no comment');", "COMMIT;"},
		{"INSERT INTO a VALUES('/* no comment');", "COMMIT;"},
		{"CREATE TABLE \"a;b\" (`c;d` TEXT, [e;f] TEXT);", "COMMIT;"},
		{"CREATE TABLE a (\n\t-- Nobody's; not even \"mine\n\tb TEXT /* it's; */\n);", "COMMIT;"},
		{"CREATE TRIGGER t AFTER INSERT ON a BEGIN UPDATE b SET c = ';'; DELETE FROM append; END;", "COMMIT;"},
		{"CREATE TRIGGER t AFTER INSERT ON a BEGIN UPDATE b SET c = CASE WHEN new.x THEN 1 ELSE 2 END; DELETE FROM d; END;", "COMMIT;"},
		{"\ncreate trigger t after insert on a begin delete from b; end;", "COMMIT;"},
		{"INSERT INTO a VALUES('cut off; "},
	} {
		if got, err := takeApart(strings.NewReader(strings.Join(want, ""))); err != nil || !slices.Equal(got, want) {
			t.Errorf("%q is taken apart as %q, %v", strings.Join(want, ""), got, err)
		}
	}
	if got, err := takeApart(strings.NewReader(" \n\t")); err != nil || len(got) != 0 {
		t.Errorf("nothing is %q, %v", got, err)
	}
}

func takeApart(dump io.Reader) (all []string, err error) {
	for statement, err := range statements(dump) {
		if err != nil {
			return all, err
		}
		all = append(all, statement)
	}
	return all, nil
}

// A statement can be longer than what is read at once, and begin or end anywhere in it.
func TestStatementsAcrossPieces(t *testing.T) {
	for _, length := range []int{0, 1, firstPiece - 40, firstPiece - 33, firstPiece - 32, firstPiece - 31, firstPiece, 5*firstPiece + 7} {
		want := []string{"INSERT INTO a VALUES('" + strings.Repeat("é;'';", length/6) + strings.Repeat("x", length%6) + "');", "\nINSERT INTO b VALUES(1);", "\nCOMMIT;"}
		got, err := takeApart(iotest.HalfReader(strings.NewReader(strings.Join(want, ""))))
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("%d: there are %d statements, %v", length, len(got), err)
		}
	}
	// What was read before an error is not taken for all of it.
	broken := io.MultiReader(strings.NewReader("COMMIT;\nSELECT 1"), iotest.ErrReader(io.ErrUnexpectedEOF))
	if got, err := takeApart(broken); !errors.Is(err, io.ErrUnexpectedEOF) || len(got) > 1 {
		t.Errorf("a dump that is cut off is %q, %v", got, err)
	}
}

// What people write must not end a statement of the backup early.
func TestRestoreKeepsWhatPeopleWrote(t *testing.T) {
	db, err := sql.Open("sqlite3", filepath.Join(t.TempDir(), "source.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE datastore (key TEXT, value BLOB);
		CREATE TABLE messages (
			-- Nobody's; it's only a comment
			id INTEGER PRIMARY KEY, body TEXT);
		CREATE TABLE counted (n INTEGER);
		CREATE TRIGGER count_messages AFTER DELETE ON messages BEGIN INSERT INTO counted VALUES (old.id); DELETE FROM datastore WHERE key = ';'; END;`); err != nil {
		t.Fatal(err)
	}
	texts := []string{
		"plain", "", "it's; done", "';--", "'); DROP TABLE messages; --", "/* ;", "line\nbreak;\nCOMMIT;\n", "\"`[;", "END;", "émoji ✨; 日本語;", "''''", `\';`,
	}
	for _, text := range texts {
		if _, err := db.Exec("INSERT INTO messages (body) VALUES (?)", text); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec("INSERT INTO datastore VALUES ('blob', ?)", []byte("\x00';\xff--")); err != nil {
		t.Fatal(err)
	}

	directory := t.TempDir()
	backup, restored := filepath.Join(directory, "backup.bak"), filepath.Join(directory, "restored.db")
	if err := WriteBackup(db, backup); err != nil {
		t.Fatal(err)
	}
	if err := Restore(backup, restored); err != nil {
		t.Fatal(err)
	}
	copied, err := sql.Open("sqlite3", restored)
	if err != nil {
		t.Fatal(err)
	}
	defer copied.Close()
	for i, want := range texts {
		var got string
		if err := copied.QueryRow("SELECT body FROM messages WHERE id = ?", i+1).Scan(&got); err != nil || got != want {
			t.Errorf("%q came back as %q, %v", want, got, err)
		}
	}
	var blob []byte
	if err := copied.QueryRow("SELECT value FROM datastore").Scan(&blob); err != nil || string(blob) != "\x00';\xff--" {
		t.Errorf("the blob is %q, %v", blob, err)
	}
	if _, err := copied.Exec("DELETE FROM messages WHERE id = 1"); err != nil {
		t.Fatal(err)
	}
	var counted int
	if err := copied.QueryRow("SELECT count(*) FROM counted").Scan(&counted); err != nil || counted != 1 {
		t.Errorf("the trigger did not come along: %d, %v", counted, err)
	}
}
