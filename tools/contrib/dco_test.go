package main

import (
	"strings"
	"testing"
)

var (
	jane   = identity{Name: "Jane Doe", Email: "jane@example.com"}
	john   = identity{Name: "John Roe", Email: "john@example.com"}
	claude = identity{Name: "Claude", Email: "noreply@anthropic.com"}
	web    = identity{Name: "GitHub", Email: "noreply@github.com"}
)

func TestDCOProblems(t *testing.T) {
	cases := []struct {
		name string
		c    commit
		want []string // substrings, one per expected problem; nil for a pass
	}{
		{
			name: "signed off by the author",
			c:    commit{Message: "Fix it\n\nSigned-off-by: Jane Doe <jane@example.com>", Author: jane, Committer: jane},
		},
		{
			name: "email compared without case, key in any case",
			c:    commit{Message: "Fix it\n\nsigned-off-by: Jane Doe <JANE@Example.com>\r\n", Author: jane, Committer: jane},
		},
		{
			name: "AI credited as co-author, the person signs off",
			c:    commit{Message: "Fix it\n\nSigned-off-by: Jane Doe <jane@example.com>\nCo-Authored-By: Claude <noreply@anthropic.com>", Author: jane, Committer: jane},
		},
		{
			name: "edited in GitHub's web interface",
			c:    commit{Message: "Fix it\n\nSigned-off-by: Jane Doe <jane@example.com>", Author: jane, Committer: web},
		},
		{
			name: "no sign-off",
			c:    commit{Message: "Fix it", Author: jane, Committer: jane},
			want: []string{"no Signed-off-by line"},
		},
		{
			name: "signed off by someone else",
			c:    commit{Message: "Fix it\n\nSigned-off-by: John Roe <john@example.com>", Author: jane, Committer: jane},
			want: []string{"no sign-off by the author Jane Doe <jane@example.com> (found John Roe <john@example.com>)"},
		},
		{
			name: "malformed sign-off",
			c:    commit{Message: "Fix it\n\nSigned-off-by: Jane Doe\nSigned-off-by: <jane@example.com>", Author: jane, Committer: jane},
			want: []string{`malformed sign-off "Signed-off-by: Jane Doe"`, `malformed sign-off "Signed-off-by: <jane@example.com>"`, "no Signed-off-by line"},
		},
		{
			name: "authored by an AI tool",
			c:    commit{Message: "Fix it\n\nSigned-off-by: Jane Doe <jane@example.com>", Author: claude, Committer: claude},
			want: []string{"authored by the automated identity Claude"},
		},
		{
			name: "the AI tool signs off",
			c:    commit{Message: "Fix it\n\nSigned-off-by: Claude <noreply@anthropic.com>", Author: claude, Committer: claude},
			want: []string{"the sign-off of Claude <noreply@anthropic.com> does not count", "authored by the automated identity"},
		},
		{
			name: "a bot signs off for a person",
			c:    commit{Message: "Fix it\n\nSigned-off-by: Jane Doe <jane@example.com>\nSigned-off-by: dependabot[bot] <49699333+dependabot[bot]@users.noreply.github.com>", Author: jane, Committer: jane},
			want: []string{"the sign-off of dependabot[bot]"},
		},
		{
			name: "committed by another person who did not sign off",
			c:    commit{Message: "Fix it\n\nSigned-off-by: Jane Doe <jane@example.com>", Author: jane, Committer: john},
			want: []string{"committed by John Roe <john@example.com>, who did not sign it off"},
		},
		{
			name: "committed by another person who signed off",
			c:    commit{Message: "Fix it\n\nSigned-off-by: Jane Doe <jane@example.com>\nSigned-off-by: John Roe <john@example.com>", Author: jane, Committer: john},
		},
		{
			name: "committed by an AI tool for a person",
			c:    commit{Message: "Fix it\n\nSigned-off-by: Jane Doe <jane@example.com>", Author: jane, Committer: claude},
			want: []string{"committed by the automated identity Claude"},
		},
		{
			name: "Copilot's identity",
			c:    commit{Message: "Fix it", Author: identity{Name: "Copilot", Email: "198982749+Copilot@users.noreply.github.com"}},
			want: []string{"authored by the automated identity Copilot"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := dcoProblems(tc.c)
			if len(got) != len(tc.want) {
				t.Fatalf("got %d problems %q, want %d matching %q", len(got), got, len(tc.want), tc.want)
			}
			for i, w := range tc.want {
				if !strings.Contains(got[i], w) {
					t.Errorf("problem %d = %q, want it to contain %q", i, got[i], w)
				}
			}
		})
	}
}

func TestIsAutomated(t *testing.T) {
	for _, e := range []string{
		"noreply@anthropic.com", "NoReply@Anthropic.com", "cursoragent@cursor.com",
		"noreply@github.com", "action@github.com",
		"41898282+github-actions[bot]@users.noreply.github.com",
		"198982749+Copilot@users.noreply.github.com", "copilot@users.noreply.github.com",
	} {
		if !isAutomated(e) {
			t.Errorf("isAutomated(%q) = false", e)
		}
	}
	for _, e := range []string{
		"jane@example.com", "86257818+GerMP21@users.noreply.github.com",
		"copilotfan@users.noreply.github.com", "someone@anthropic.com",
	} {
		if isAutomated(e) {
			t.Errorf("isAutomated(%q) = true", e)
		}
	}
}

func TestNoreplyAccount(t *testing.T) {
	cases := []struct {
		email string
		want  account
		ok    bool
	}{
		{"86257818+GerMP21@users.noreply.github.com", account{Login: "germp21", ID: 86257818, Type: "User"}, true},
		{"jdoe@users.noreply.github.com", account{Login: "jdoe", Type: "User"}, true},
		{"jane@example.com", account{}, false},
		{"-bad@users.noreply.github.com", account{}, false},
	}
	for _, tc := range cases {
		got, ok := noreplyAccount(tc.email)
		if ok != tc.ok || got != tc.want {
			t.Errorf("noreplyAccount(%q) = %+v, %v; want %+v, %v", tc.email, got, ok, tc.want, tc.ok)
		}
	}
}
