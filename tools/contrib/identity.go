package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// identity is a name and email as Git records them: a commit's author or
// committer, or the value of a Signed-off-by or Co-authored-by trailer.
type identity struct {
	Name  string
	Email string
}

func (i identity) String() string { return fmt.Sprintf("%s <%s>", i.Name, i.Email) }

// account is a GitHub account, as the REST API returns it.
type account struct {
	Login string `json:"login"`
	ID    int64  `json:"id"`
	Type  string `json:"type"`
}

func (a account) isBot() bool { return a.Type == "Bot" }

// trailers returns the identities named by every line of message that starts
// with key and a colon, compared case-insensitively (GitHub reads
// "Co-authored-by" in any case, and the DCO check accepts any case too). A
// line with the key but not in the form "Name <email>" is returned in
// malformed, so a sign-off that was meant but mistyped is reported instead of
// silently ignored.
func trailers(message, key string) (ids []identity, malformed []string) {
	prefix := strings.ToLower(key) + ":"
	for _, line := range strings.Split(strings.ReplaceAll(message, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(strings.ToLower(line), prefix) {
			continue
		}
		id, ok := parseIdentity(strings.TrimSpace(line[len(prefix):]))
		if !ok {
			malformed = append(malformed, line)
			continue
		}
		ids = append(ids, id)
	}
	return ids, malformed
}

// parseIdentity reads "Name <email>". The name must not be empty, and the
// email must have exactly one @ with something on both sides.
func parseIdentity(s string) (identity, bool) {
	lt := strings.LastIndex(s, "<")
	if lt < 0 || !strings.HasSuffix(s, ">") {
		return identity{}, false
	}
	name := strings.TrimSpace(s[:lt])
	email := strings.TrimSpace(s[lt+1 : len(s)-1])
	if name == "" || !validEmail(email) {
		return identity{}, false
	}
	return identity{Name: name, Email: email}, true
}

func validEmail(email string) bool {
	local, domain, ok := strings.Cut(email, "@")
	return ok && local != "" && domain != "" &&
		!strings.ContainsAny(email, " \t<>") && !strings.Contains(domain, "@")
}

func sameEmail(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

// webFlowEmail is the committer GitHub records for commits made in its web
// interface (an edit, a suggestion, a squash merge). The author is still the
// person, so it is accepted as a committer, never as an author or a sign-off.
const webFlowEmail = "noreply@github.com"

// automatedEmails are identities that coding tools and services commit under.
// A tool cannot certify the DCO or sign the CLA: the person who used it does
// (CONTRIBUTING.md, "Signing off your commits (DCO)").
var automatedEmails = map[string]bool{
	"noreply@anthropic.com":  true, // Claude Code
	"cursoragent@cursor.com": true, // Cursor's background agent
	"action@github.com":      true, // the usual GitHub Actions identity
	webFlowEmail:             true,
}

// copilotNoreply matches the GitHub Copilot coding agent's commit identity.
var copilotNoreply = regexp.MustCompile(`^(\d+\+)?copilot@users\.noreply\.github\.com$`)

// isAutomated reports whether email belongs to a bot, an AI tool or GitHub
// itself rather than to a person.
func isAutomated(email string) bool {
	e := strings.ToLower(strings.TrimSpace(email))
	return automatedEmails[e] ||
		strings.HasSuffix(e, "[bot]@users.noreply.github.com") ||
		copilotNoreply.MatchString(e)
}

// githubNoreply matches GitHub's private commit emails: "ID+login@..." since
// 2017, "login@..." before.
var githubNoreply = regexp.MustCompile(`^(?:(\d+)\+)?([A-Za-z0-9](?:[A-Za-z0-9-]*[A-Za-z0-9])?)@users\.noreply\.github\.com$`)

// noreplyAccount returns the account a GitHub noreply email belongs to. The
// ID is 0 for the old form, which names only the login.
func noreplyAccount(email string) (account, bool) {
	m := githubNoreply.FindStringSubmatch(strings.ToLower(strings.TrimSpace(email)))
	if m == nil {
		return account{}, false
	}
	a := account{Login: m[2], Type: "User"}
	if m[1] != "" {
		id, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil {
			return account{}, false
		}
		a.ID = id
	}
	return a, true
}
