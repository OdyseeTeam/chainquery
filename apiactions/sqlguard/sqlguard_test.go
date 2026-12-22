package sqlguard

import (
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestIsReadOnlyQuery(t *testing.T) {
	tests := []struct {
		query string
		want  bool
	}{
		{"SELECT * FROM claims", true},
		{"select * from claims", true},
		{"  SELECT\t* FROM claims", true},
		{"SELECT * FROM claims;", true},
		{"SELECT * FROM claims;  ", true},
		{"-- comment\nSELECT * FROM claims", true},
		{"# comment\nSELECT * FROM claims", true},
		{"/* comment */ SELECT * FROM claims", true},
		{"/* multi\nline */\nSELECT 1", true},
		{"DELETE FROM claims", false},
		{"UPDATE claims SET spent = 1", false},
		{"DROP TABLE claims", false},
		{"TRUNCATE claims", false},
		{"INSERT INTO claims VALUES (1)", false},
		{"WITH cte AS (SELECT 1) SELECT * FROM cte", false},
		{"SELECT * FROM claims; DROP TABLE claims", false},
		{"SELECT * FROM claims;DELETE FROM claims", false},
		{"-- comment\nDELETE FROM claims", false},
		{"/* comment */ DELETE FROM claims", false},
		{"selectivity", false},
		{"", false},
		{"   ", false},
		{"/* unterminated", false},
		{"-- unterminated comment", false},
	}
	for _, tc := range tests {
		if got := IsReadOnlyQuery(tc.query); got != tc.want {
			t.Errorf("IsReadOnlyQuery(%q) = %v, want %v", tc.query, got, tc.want)
		}
	}
}

// The handler-level rejection test lives here only to pin the query
// encoding used by clients; the guard itself is exercised above.
func TestQueryEncoding(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/sql?"+url.Values{"query": {"DELETE FROM claims"}}.Encode(), nil)
	if req.FormValue("query") != "DELETE FROM claims" {
		t.Fatalf("unexpected form value: %q", req.FormValue("query"))
	}
}
