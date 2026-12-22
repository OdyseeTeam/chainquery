// Package sqlguard validates queries for the public, read-only SQL API.
package sqlguard

import "strings"

// IsReadOnlyQuery reports whether query is a single SELECT statement.
// Leading whitespace and SQL comments are ignored so they cannot smuggle
// a non-SELECT statement past the check, and stacked statements
// ("SELECT ...; DROP TABLE ...") are rejected.
func IsReadOnlyQuery(query string) bool {
	q := strings.TrimSpace(query)
	for {
		switch {
		case strings.HasPrefix(q, "--"):
			if i := strings.IndexByte(q, '\n'); i >= 0 {
				q = strings.TrimSpace(q[i+1:])
			} else {
				return false
			}
		case strings.HasPrefix(q, "#"):
			if i := strings.IndexByte(q, '\n'); i >= 0 {
				q = strings.TrimSpace(q[i+1:])
			} else {
				return false
			}
		case strings.HasPrefix(q, "/*"):
			if i := strings.Index(q[2:], "*/"); i >= 0 {
				q = strings.TrimSpace(q[2+i+2:])
			} else {
				return false
			}
		default:
			if idx := strings.Index(q, ";"); idx >= 0 && strings.TrimSpace(q[idx+1:]) != "" {
				return false
			}
			return len(q) > 6 && strings.EqualFold(q[:6], "select") && strings.ContainsRune(" \t\n\r", rune(q[6]))
		}
	}
}
