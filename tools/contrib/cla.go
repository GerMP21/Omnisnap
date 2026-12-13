package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// The CLA every contributor signs. claSHA256 is the SHA-256 of CLA.md with
// LF line endings: the check refuses to run when the file no longer matches,
// and TestCLADocumentMatchesItsVersion fails, so the text cannot change
// without a new version, whose signatures go to a new file. Bump claVersion,
// claPhrase and claSHA256 together, and the version in CLA.md.
const (
	claDocument = "CLA.md"
	claVersion  = "1.0"
	claSHA256   = "d4264b844d80172073a01b9592fdd9f9578cbe47c1a245320e40c28cd2fd6041"
	claPhrase   = "I have read the Omnisnap Individual CLA 1.0 and I hereby sign it."
	claRecheck  = "recheck"

	// signaturesBranch holds the signature record, apart from the code: an
	// orphan branch the workflow's token can write, which must not be
	// protected.
	signaturesBranch = "cla-signatures"
	signaturesPath   = "signatures/individual-cla-" + claVersion + ".json"

	claContext    = "Omnisnap CLA"
	commentMarker = "<!-- omnisnap-cla -->"
)

// claDocumentHash returns the SHA-256 of the CLA document under root, with
// CRLF read as LF so a Windows checkout hashes the same.
func claDocumentHash(root string) (string, error) {
	b, err := os.ReadFile(filepath.Join(root, claDocument))
	if err != nil {
		return "", fmt.Errorf("contrib: read %s: %w", claDocument, err)
	}
	sum := sha256.Sum256(bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")))
	return hex.EncodeToString(sum[:]), nil
}

// signatureFile is the record of everyone who signed one CLA version.
type signatureFile struct {
	Document   string      `json:"document"`
	Version    string      `json:"version"`
	SHA256     string      `json:"sha256"`
	Signatures []signature `json:"signatures"`
}

// signature is one person's signature. The numeric GitHub ID is the key: a
// login can be renamed, and later taken by someone else.
type signature struct {
	GitHubID    int64  `json:"github_id"`
	Login       string `json:"login"`
	SignedAt    string `json:"signed_at"`
	PullRequest int    `json:"pull_request"`
	CommentID   int64  `json:"comment_id"`
	CommentURL  string `json:"comment_url"`
}

func (f signatureFile) signed(id int64) bool {
	for _, s := range f.Signatures {
		if s.GitHubID == id {
			return true
		}
	}
	return false
}

// loadSignatures reads the record for the current version. A missing branch
// or file is an empty record.
func loadSignatures(ctx context.Context, gh *client) (signatureFile, string, fileState, error) {
	f := signatureFile{Document: claDocument, Version: claVersion, SHA256: claSHA256}
	data, sha, state, err := gh.readFile(ctx, signaturesBranch, signaturesPath)
	if err != nil || state != fileFound {
		return f, sha, state, err
	}
	if err := json.Unmarshal(data, &f); err != nil {
		return f, "", 0, fmt.Errorf("contrib: %s on %s: %w", signaturesPath, signaturesBranch, err)
	}
	if f.Version != claVersion || f.SHA256 != claSHA256 {
		return f, "", 0, fmt.Errorf("contrib: %s on %s records version %s (%s), not %s (%s)", signaturesPath, signaturesBranch, f.Version, f.SHA256, claVersion, claSHA256)
	}
	return f, sha, state, nil
}

// maxWriteAttempts bounds the retries when another run writes the record at
// the same time.
const maxWriteAttempts = 5

// recordSignature adds sig to the record, unless that person already signed.
// It rereads and retries when a concurrent run changed the record first.
func recordSignature(ctx context.Context, gh *client, sig signature) (already bool, err error) {
	for attempt := 1; attempt <= maxWriteAttempts; attempt++ {
		f, sha, state, err := loadSignatures(ctx, gh)
		if err != nil {
			return false, err
		}
		if f.signed(sig.GitHubID) {
			return true, nil
		}
		f.Signatures = append(f.Signatures, sig)
		data, err := json.MarshalIndent(f, "", "  ")
		if err != nil {
			return false, fmt.Errorf("contrib: encode signatures: %w", err)
		}
		data = append(data, '\n')
		msg := fmt.Sprintf("Record the CLA %s signature of %s (pull request %d)", claVersion, sig.Login, sig.PullRequest)
		if state == noBranch {
			err = gh.createBranchWithFile(ctx, signaturesBranch, signaturesPath, msg, data)
		} else {
			err = gh.putFile(ctx, signaturesBranch, signaturesPath, sha, msg, data)
		}
		if isStatus(err, http.StatusConflict, http.StatusUnprocessableEntity) && attempt < maxWriteAttempts {
			time.Sleep(time.Duration(attempt) * 500 * time.Millisecond)
			continue
		}
		return false, err
	}
	return false, fmt.Errorf("contrib: the signature record kept changing; giving up after %d attempts", maxWriteAttempts)
}

// requiredSigners returns the accounts that must have signed the CLA for a
// pull request: whoever opened it, the author of every commit, and every
// person a Co-authored-by trailer credits. Bots, AI tools and the repository
// owner (the licensor) sign nothing. problems lists the contributors who
// cannot be matched to a GitHub account, and so could never sign: the check
// fails until they are fixed.
func requiredSigners(ctx context.Context, opener account, commits []commit, ownerID int64, lookup func(context.Context, string) (account, error)) (signers []account, problems []string, err error) {
	seen := map[int64]bool{}
	add := func(a account) {
		if a.isBot() || a.ID == ownerID || seen[a.ID] {
			return
		}
		seen[a.ID] = true
		signers = append(signers, a)
	}
	// resolve finds the account behind an email: one already linked in this
	// pull request, or a GitHub noreply address.
	linked := map[string]account{}
	for _, c := range commits {
		if c.AuthorAccount != nil {
			linked[strings.ToLower(c.Author.Email)] = *c.AuthorAccount
		}
	}
	resolve := func(email string) (account, bool, error) {
		if a, ok := linked[strings.ToLower(email)]; ok {
			return a, true, nil
		}
		a, ok := noreplyAccount(email)
		if !ok {
			return account{}, false, nil
		}
		if a.ID == 0 {
			// The old noreply form names only the login.
			found, err := lookup(ctx, a.Login)
			if isStatus(err, http.StatusNotFound) {
				return account{}, false, nil
			}
			if err != nil {
				return account{}, false, err
			}
			a = found
		}
		return a, true, nil
	}

	add(opener)
	for _, c := range commits {
		switch {
		case c.AuthorAccount != nil:
			add(*c.AuthorAccount)
		case isAutomated(c.Author.Email):
			problems = append(problems, fmt.Sprintf("commit %s is authored by the automated identity %s: re-author it under your own name", c.short(), c.Author))
		default:
			a, ok, err := resolve(c.Author.Email)
			if err != nil {
				return nil, nil, err
			}
			if ok {
				add(a)
			} else {
				problems = append(problems, fmt.Sprintf("commit %s: the author's email <%s> belongs to no GitHub account, so its author cannot sign. Add the email to your GitHub account, or commit with your GitHub noreply address, and amend the commit", c.short(), c.Author.Email))
			}
		}
		coauthors, malformed := trailers(c.Message, "Co-authored-by")
		for _, m := range malformed {
			problems = append(problems, fmt.Sprintf("commit %s: malformed trailer %q: write it as \"Co-authored-by: Name <email>\"", c.short(), m))
		}
		for _, co := range coauthors {
			if isAutomated(co.Email) {
				continue // a tool's credit, which CONTRIBUTING.md asks for
			}
			a, ok, err := resolve(co.Email)
			if err != nil {
				return nil, nil, err
			}
			if !ok {
				problems = append(problems, fmt.Sprintf("commit %s: the co-author %s cannot be matched to a GitHub account, so they cannot sign. Credit them with their GitHub noreply address (ID+login@users.noreply.github.com)", c.short(), co))
				continue
			}
			add(a)
		}
	}
	sort.Slice(signers, func(i, j int) bool { return strings.ToLower(signers[i].Login) < strings.ToLower(signers[j].Login) })
	return signers, problems, nil
}

// normalizeComment folds whitespace, so a signature pasted with a trailing
// newline or doubled space still counts. Nothing else is forgiven.
func normalizeComment(s string) string { return strings.Join(strings.Fields(s), " ") }

// claComment is the pull request comment that asks for the missing
// signatures, or says that everyone signed.
func claComment(docURL, entityURL string, unsigned []account, problems []string) string {
	var b strings.Builder
	b.WriteString(commentMarker + "\n### Contributor License Agreement\n\n")
	if len(unsigned) == 0 && len(problems) == 0 {
		fmt.Fprintf(&b, "Everyone who contributed to this pull request has signed the [Omnisnap Individual CLA](%s) %s. Thank you!\n", docURL, claVersion)
		return b.String()
	}
	fmt.Fprintf(&b, "Thank you for your pull request! Before it can be merged, everyone who contributed to it must sign the [Omnisnap Individual CLA](%s) (version %s). If you contribute for an employer or a client that may own your work, read section 5.2 first: it may also need to sign the [Entity CLA](%s).\n\n", docURL, claVersion, entityURL)
	if len(unsigned) > 0 {
		b.WriteString("To sign, read the agreement, then post a comment on this pull request from your own account whose entire text is:\n\n")
		b.WriteString("```\n" + claPhrase + "\n```\n\nStill to sign:\n\n")
		for _, a := range unsigned {
			fmt.Fprintf(&b, "- @%s\n", a.Login)
		}
		b.WriteString("\n")
	}
	if len(problems) > 0 {
		b.WriteString("To fix before the check can pass:\n\n")
		for _, p := range problems {
			fmt.Fprintf(&b, "- %s\n", p)
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "Post `%s` to run the check again. Signatures are recorded publicly, as section 12 of the agreement describes.\n", claRecheck)
	return b.String()
}
