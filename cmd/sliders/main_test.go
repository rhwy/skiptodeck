package main

import (
	"context"
	"testing"
)

func TestUsageAndInvalidConfiguration(t *testing.T) {
	for _, tc := range []struct {
		args []string
		code int
	}{{[]string{"--help"}, 0}, {[]string{"--version"}, 0}, {[]string{"unknown"}, 2}, {[]string{"prepare"}, 2}, {[]string{"extract", "example", "--only", "invalid", "--json"}, 2},
		{[]string{"extract", "example", "--focus", "center"}, 2},
		{[]string{"extract", "example", "--focus", "top-right", "--include", "0%,0%-100%,100%"}, 2},
		{[]string{"extract", "example", "--focus", "top-right", "--exclude", "0%,0%-25%,100%"}, 2}} {
		if code := run(context.Background(), tc.args); code != tc.code {
			t.Fatalf("%v: got %d want %d", tc.args, code, tc.code)
		}
	}
}
