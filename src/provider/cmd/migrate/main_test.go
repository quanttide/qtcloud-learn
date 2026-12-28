package main

import "testing"

func TestParseArgs(t *testing.T) {
	cases := []struct {
		args  []string
		cmd   string
		apply bool
	}{
		{args: []string{"portfolio-slugs"}, cmd: "portfolio-slugs", apply: false},
		{args: []string{"portfolio-slugs", "-apply"}, cmd: "portfolio-slugs", apply: true},
		{args: []string{"-apply", "artifact-refs"}, cmd: "artifact-refs", apply: true},
		{args: []string{"artifact-refs", "-apply"}, cmd: "artifact-refs", apply: true},
		{args: []string{"user-ids"}, cmd: "user-ids", apply: false},
	}
	for _, tc := range cases {
		cmd, apply := parseArgs(tc.args)
		if cmd != tc.cmd || apply != tc.apply {
			t.Errorf("parseArgs(%v) = (%q, %v), want (%q, %v)", tc.args, cmd, apply, tc.cmd, tc.apply)
		}
	}
}
