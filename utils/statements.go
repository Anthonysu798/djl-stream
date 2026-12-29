package utils

import (
	"errors"
	"io"
	"iter"
	"strings"
)

// firstPiece is how much of a dump is read at first. Most statements are far shorter.
const firstPiece = 64 * 1024

// statements returns the statements of a dump one after the other, each with its
// semicolon, or the error that ended it. The dump is not read into memory as a whole,
// and the SQLite driver copies all that is left of a text for each statement in it.
//
// A semicolon does not end a statement within quotes, in a comment, or between the
// BEGIN and END of a trigger. What comes after the last one is returned as well.
func statements(dump io.Reader) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		piece, rest := make([]byte, firstPiece), ""
		for isAll := false; ; {
			if end := endOfStatement(rest); end > 0 {
				if !yield(rest[:end], nil) {
					return
				}
				rest = rest[end:]
				continue
			}
			if isAll {
				if strings.TrimSpace(rest) != "" {
					yield(rest, nil)
				}
				return
			}
			// It goes on in what comes next. It is looked at again from its beginning, so
			// more is read each time that one is long.
			if len(rest) > len(piece) {
				piece = make([]byte, 2*len(rest))
			}
			count, err := fill(piece, dump)
			if err != nil && !errors.Is(err, io.EOF) {
				yield("", err)
				return
			}
			isAll = err != nil
			rest += string(piece[:count])
		}
	}
}

// fill is like io.ReadFull, but a dump that was cut off is not the same as its end.
func fill(piece []byte, dump io.Reader) (count int, err error) {
	for count < len(piece) && err == nil {
		var more int
		more, err = dump.Read(piece[count:])
		count += more
	}
	return count, err
}

// endOfStatement returns the position after the first statement, or 0 when it goes on.
func endOfStatement(sql string) int {
	isTrigger := strings.HasPrefix(strings.ToUpper(firstPart(sql)), "CREATE TRIGGER ")
	for i := 0; i < len(sql); i++ {
		switch c := sql[i]; {
		case c == '\'' || c == '"' || c == '`':
			// A quote within quotes is written twice, which reads like two texts.
			i = after(sql, i+1, string(c))
		case c == '[':
			i = after(sql, i+1, "]")
		case strings.HasPrefix(sql[i:], "--"):
			i = after(sql, i, "\n")
		case strings.HasPrefix(sql[i:], "/*"):
			i = after(sql, i+2, "*/")
		case c == ';' && (!isTrigger || endsTrigger(sql[:i])):
			return i + 1
		}
	}
	return 0
}

// firstPart is enough of a statement to see what it is.
func firstPart(sql string) string {
	sql = strings.TrimSpace(sql)
	return sql[:min(len(sql), len("CREATE TRIGGER "))]
}

func endsTrigger(sql string) bool {
	// The END of a CASE comes after a value, and that of the trigger after a statement.
	words := strings.TrimSpace(sql)
	return len(words) > 3 && strings.EqualFold(words[len(words)-3:], "END") && strings.HasSuffix(strings.TrimSpace(words[:len(words)-3]), ";")
}

// after returns the last position of the first match from a position on, or the end.
func after(sql string, from int, match string) int {
	if at := strings.Index(sql[from:], match); at >= 0 {
		return from + at + len(match) - 1
	}
	return len(sql)
}
