package pubmed

import (
	"context"
	"net/url"
	"strings"
	"testing"
)

func TestSearchCoverage(t *testing.T) {
	for _, tc := range []struct {
		name      string
		requested *int
		confirmed bool
		want      string
	}{
		{"flag alone", nil, true, "10"},
		{"unconfirmed", intp(101), false, "100"},
		{"confirmed", intp(101), true, "101"},
		{"hard limit", intp(10001), true, "10000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := serviceFor(t, func(u *url.URL) (string, int, error) {
				if strings.Contains(u.Path, "esearch") {
					if got := u.Query().Get("retmax"); got != tc.want {
						t.Fatalf("retmax=%s, want %s", got, tc.want)
					}
					return `{"esearchresult":{"count":"10001","idlist":["1","2"]}}`, 200, nil
				}
				return `{"result":{"1":{"source":"J"}}}`, 200, nil
			})
			r := s.ExecuteSearch(t.Context(), SearchInput{Query: "topic", Retmax: tc.requested, ConfirmFull: tc.confirmed})
			// A successful summary request can still omit IDs.
			if r["total_count"] != 10001 || r["partial"] != false || len(r["papers"].([]Record)) != 1 {
				t.Fatal(r)
			}
		})
	}
}

func TestZeroCountNeedsSearchCheck(t *testing.T) {
	for _, fail := range []bool{false, true} {
		s := serviceFor(t, func(*url.URL) (string, int, error) {
			if fail {
				return "", 0, context.DeadlineExceeded
			}
			return `{"esearchresult":{"count":"0","idlist":[]}}`, 200, nil
		})
		if n := s.GetTotalCount(t.Context(), "topic"); n != 0 {
			t.Fatalf("count=%d", n)
		}
		r := s.ExecuteSearch(t.Context(), SearchInput{Query: "topic", Retmax: intp(1)})
		if r["total_count"] != 0 || (r["error"] != nil) != fail {
			t.Fatalf("fail=%t: %v", fail, r)
		}
	}
}
