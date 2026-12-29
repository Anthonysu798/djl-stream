package utils

import (
	"iter"
	"strings"
)

// statements returns the statements of a dump one after the other, each with its
// semicolon. The SQLite driver copies all that is left of a text for each statement
// in it, so a large dump has to be handed over in parts.
//
// A semicolon does not end a statement within quotes, in a comment, or between the
// BEGIN and END of a trigger. What comes after the last one is returned as well.
func statements(sql string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for sql != "" {
			end := endOfStatement(sql)
			if statement := sql[:end]; strings.TrimSpace(statement) != "" && !yield(statement) {
				return
			}
			sql = sql[end:]
		}
	}
}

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
	return len(sql)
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
