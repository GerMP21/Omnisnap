package main

import (
	"fmt"
	"strings"
)

// commit is one commit of a pull request, as the check needs it.
type commit struct {
	SHA       string
	Message   string
	Author    identity
	Committer identity
	// AuthorAccount is the GitHub account linked to the author's email, or
	// nil when the email belongs to no account.
	AuthorAccount *account
}

func (c commit) short() string {
	if len(c.SHA) > 7 {
		return c.SHA[:7]
	}
	return c.SHA
}

// dcoProblems returns every reason c fails the project's DCO rules
// (CONTRIBUTING.md, "Signing off your commits (DCO)"), or nil when it passes:
//
//   - The author signs it off: a Signed-off-by trailer whose email is the
//     author's (case-insensitive), with a name.
//   - A committer other than the author signs it off too, as everyone who
//     handles a contribution does under clause (c), unless the committer is
//     GitHub's web interface.
//   - No author, committer or sign-off is an automated identity: a bot or an
//     AI tool cannot make the certificate, only a person can.
//   - No Signed-off-by line is malformed.
//
// Merge commits are held to the same rules: a merge can carry changes of its
// own, and git merge --signoff exists.
func dcoProblems(c commit) []string {
	var out []string
	signoffs, malformed := trailers(c.Message, "Signed-off-by")
	for _, m := range malformed {
		out = append(out, fmt.Sprintf("malformed sign-off %q: write it as \"Signed-off-by: Your Name <you@example.com>\"", m))
	}
	for _, s := range signoffs {
		if isAutomated(s.Email) {
			out = append(out, fmt.Sprintf("the sign-off of %s does not count: it is an automated identity, and only a person can certify the DCO", s))
		}
	}

	switch {
	case isAutomated(c.Author.Email):
		out = append(out, fmt.Sprintf("authored by the automated identity %s: re-author the commit under your own name and sign it off", c.Author))
	case !signedOffBy(signoffs, c.Author.Email):
		out = append(out, missingSignoff(c.Author, signoffs))
	}

	if c.Committer.Email != "" && !sameEmail(c.Committer.Email, c.Author.Email) {
		switch {
		case sameEmail(c.Committer.Email, webFlowEmail):
			// GitHub's web interface committed it on the author's behalf.
		case isAutomated(c.Committer.Email):
			out = append(out, fmt.Sprintf("committed by the automated identity %s: commit it again yourself", c.Committer))
		case !signedOffBy(signoffs, c.Committer.Email):
			out = append(out, fmt.Sprintf("committed by %s, who did not sign it off: everyone who commits someone else's work adds their own sign-off", c.Committer))
		}
	}
	return out
}

func signedOffBy(signoffs []identity, email string) bool {
	for _, s := range signoffs {
		if sameEmail(s.Email, email) && !isAutomated(s.Email) {
			return true
		}
	}
	return false
}

func missingSignoff(author identity, signoffs []identity) string {
	if len(signoffs) == 0 {
		return "no Signed-off-by line: sign it off with git commit -s (or git commit --amend --no-edit --signoff)"
	}
	found := make([]string, len(signoffs))
	for i, s := range signoffs {
		found[i] = s.String()
	}
	return fmt.Sprintf("no sign-off by the author %s (found %s): the sign-off's email must be the commit author's", author, strings.Join(found, ", "))
}
