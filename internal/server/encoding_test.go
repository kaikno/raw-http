package server

import "testing"

func TestSelectEncoding(t *testing.T) {
	for header, want := range map[string]string{
		"":                           "identity",
		"br":                         "identity",
		"xgzip":                      "identity",
		"*":                          "gzip",
		"br, gZiP":                   "gzip",
		"gzip; q=0":                  "identity",
		"gzip;q=1.1":                 "identity",
		"gzip;q=0.1234":              "identity",
		"gzip;q=0, *;q=1":            "identity",
		"gzip;q=0.1, identity;q=0.5": "identity",
		"gzip, identity;q=0":         "gzip",
		"identity;q=0, br":           "",
		"*;q=0":                      "",
		"*;q=0, identity;q=0.5":      "identity",
	} {
		if got := selectEncoding(header); got != want {
			t.Errorf("Accept-Encoding %q selected %q, want %q", header, got, want)
		}
	}
}
