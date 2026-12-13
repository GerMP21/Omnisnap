package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// client is the little of GitHub's REST API the checks use. It is written
// against net/http rather than a library: the standard library comes first
// (specs/CONVENTIONS.md, "Dependencies").
type client struct {
	api   string // e.g. https://api.github.com
	repo  string // owner/name
	token string
	hc    *http.Client
}

func newClient(api, repo, token string) *client {
	return &client{api: strings.TrimRight(api, "/"), repo: repo, token: token, hc: &http.Client{Timeout: 30 * time.Second}}
}

// apiError is a response outside 2xx.
type apiError struct {
	Method, Path string
	Status       int
	Body         string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("contrib: GitHub %s %s: %d %s", e.Method, e.Path, e.Status, e.Body)
}

func isStatus(err error, codes ...int) bool {
	var e *apiError
	if !errors.As(err, &e) {
		return false
	}
	for _, c := range codes {
		if e.Status == c {
			return true
		}
	}
	return false
}

func (c *client) do(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("contrib: encode %s %s: %w", method, path, err)
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.api+path, body)
	if err != nil {
		return fmt.Errorf("contrib: %s %s: %w", method, path, err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return fmt.Errorf("contrib: %s %s: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return fmt.Errorf("contrib: read %s %s: %w", method, path, err)
	}
	if resp.StatusCode/100 != 2 {
		msg := strings.TrimSpace(string(data))
		if len(msg) > 300 {
			msg = msg[:300] + "…"
		}
		return &apiError{Method: method, Path: path, Status: resp.StatusCode, Body: msg}
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("contrib: decode %s %s: %w", method, path, err)
		}
	}
	return nil
}

func (c *client) repoPath(format string, args ...any) string {
	return "/repos/" + c.repo + fmt.Sprintf(format, args...)
}

// pullRequest is the part of a pull request the checks read.
type pullRequest struct {
	Number            int     `json:"number"`
	User              account `json:"user"`
	AuthorAssociation string  `json:"author_association"`
	Commits           int     `json:"commits"`
	Head              struct {
		SHA string `json:"sha"`
	} `json:"head"`
}

func (c *client) pullRequest(ctx context.Context, n int) (pullRequest, error) {
	var pr pullRequest
	err := c.do(ctx, http.MethodGet, c.repoPath("/pulls/%d", n), nil, &pr)
	return pr, err
}

// maxPRCommits is the most commits the pull request commits endpoint lists.
const maxPRCommits = 250

// prCommits lists every commit of pull request n, which has total commits.
// GitHub lists at most 250, so a larger pull request is refused rather than
// checked in part.
func (c *client) prCommits(ctx context.Context, n, total int) ([]commit, error) {
	if total > maxPRCommits {
		return nil, fmt.Errorf("contrib: pull request #%d has %d commits, more than the %d GitHub lists: split it, or squash it locally", n, total, maxPRCommits)
	}
	type apiIdentity struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	type apiCommit struct {
		SHA    string `json:"sha"`
		Commit struct {
			Message   string      `json:"message"`
			Author    apiIdentity `json:"author"`
			Committer apiIdentity `json:"committer"`
		} `json:"commit"`
		Author *account `json:"author"`
	}
	var out []commit
	for page := 1; ; page++ {
		var batch []apiCommit
		if err := c.do(ctx, http.MethodGet, c.repoPath("/pulls/%d/commits?per_page=100&page=%d", n, page), nil, &batch); err != nil {
			return nil, err
		}
		for _, a := range batch {
			out = append(out, commit{
				SHA:           a.SHA,
				Message:       a.Commit.Message,
				Author:        identity(a.Commit.Author),
				Committer:     identity(a.Commit.Committer),
				AuthorAccount: a.Author,
			})
		}
		if len(batch) < 100 {
			break
		}
	}
	if total > 0 && len(out) != total {
		return nil, fmt.Errorf("contrib: pull request #%d has %d commits, but GitHub listed %d", n, total, len(out))
	}
	return out, nil
}

func (c *client) user(ctx context.Context, login string) (account, error) {
	var a account
	err := c.do(ctx, http.MethodGet, "/users/"+url.PathEscape(login), nil, &a)
	return a, err
}

// setStatus sets a commit status. GitHub caps the description at 140
// characters.
func (c *client) setStatus(ctx context.Context, sha, state, statusContext, description, targetURL string) error {
	if r := []rune(description); len(r) > 140 {
		description = string(r[:139]) + "…"
	}
	in := map[string]string{"state": state, "context": statusContext, "description": description}
	if targetURL != "" {
		in["target_url"] = targetURL
	}
	return c.do(ctx, http.MethodPost, c.repoPath("/statuses/%s", sha), in, nil)
}

type issueComment struct {
	ID   int64   `json:"id"`
	Body string  `json:"body"`
	User account `json:"user"`
}

func (c *client) issueComments(ctx context.Context, n int) ([]issueComment, error) {
	var out []issueComment
	for page := 1; ; page++ {
		var batch []issueComment
		if err := c.do(ctx, http.MethodGet, c.repoPath("/issues/%d/comments?per_page=100&page=%d", n, page), nil, &batch); err != nil {
			return nil, err
		}
		out = append(out, batch...)
		if len(batch) < 100 {
			return out, nil
		}
	}
}

func (c *client) createComment(ctx context.Context, n int, body string) error {
	return c.do(ctx, http.MethodPost, c.repoPath("/issues/%d/comments", n), map[string]string{"body": body}, nil)
}

func (c *client) updateComment(ctx context.Context, id int64, body string) error {
	return c.do(ctx, http.MethodPatch, c.repoPath("/issues/comments/%d", id), map[string]string{"body": body}, nil)
}

// fileState says where a file on a branch stands.
type fileState int

const (
	noBranch fileState = iota // the branch does not exist
	noFile                    // the branch exists, the file does not
	fileFound
)

// readFile returns path's bytes on branch and its blob SHA. It reads the blob
// through the Git data API, which, unlike the contents API, serves files over
// 1 MB.
func (c *client) readFile(ctx context.Context, branch, path string) ([]byte, string, fileState, error) {
	var meta struct {
		SHA  string `json:"sha"`
		Type string `json:"type"`
	}
	err := c.do(ctx, http.MethodGet, c.repoPath("/contents/%s?ref=%s", path, url.QueryEscape(branch)), nil, &meta)
	if isStatus(err, http.StatusNotFound) {
		berr := c.do(ctx, http.MethodGet, c.repoPath("/branches/%s", url.PathEscape(branch)), nil, nil)
		switch {
		case isStatus(berr, http.StatusNotFound):
			return nil, "", noBranch, nil
		case berr != nil:
			return nil, "", 0, berr
		}
		return nil, "", noFile, nil
	}
	if err != nil {
		return nil, "", 0, err
	}
	if meta.Type != "file" {
		return nil, "", 0, fmt.Errorf("contrib: %s on %s is a %s, not a file", path, branch, meta.Type)
	}
	var blob struct {
		Content  string `json:"content"`
		Encoding string `json:"encoding"`
	}
	if err := c.do(ctx, http.MethodGet, c.repoPath("/git/blobs/%s", meta.SHA), nil, &blob); err != nil {
		return nil, "", 0, err
	}
	if blob.Encoding != "base64" {
		return nil, "", 0, fmt.Errorf("contrib: blob %s has encoding %q", meta.SHA, blob.Encoding)
	}
	data, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(blob.Content, "\n", ""))
	if err != nil {
		return nil, "", 0, fmt.Errorf("contrib: decode blob %s: %w", meta.SHA, err)
	}
	return data, meta.SHA, fileFound, nil
}

// putFile writes path on an existing branch. sha is the blob being replaced,
// or empty for a new file; GitHub refuses the write (409 or 422) when it is no
// longer the file's current blob, so a concurrent writer is never overwritten.
func (c *client) putFile(ctx context.Context, branch, path, sha, message string, data []byte) error {
	in := map[string]string{
		"message": message,
		"content": base64.StdEncoding.EncodeToString(data),
		"branch":  branch,
	}
	if sha != "" {
		in["sha"] = sha
	}
	return c.do(ctx, http.MethodPut, c.repoPath("/contents/%s", path), in, nil)
}

// createBranchWithFile creates branch as an orphan whose only commit holds
// path, so the record shares no history with the code. GitHub answers 422 if
// another run created the branch first.
func (c *client) createBranchWithFile(ctx context.Context, branch, path, message string, data []byte) error {
	var tree, cmt struct {
		SHA string `json:"sha"`
	}
	treeIn := map[string]any{"tree": []map[string]string{{"path": path, "mode": "100644", "type": "blob", "content": string(data)}}}
	if err := c.do(ctx, http.MethodPost, c.repoPath("/git/trees"), treeIn, &tree); err != nil {
		return err
	}
	commitIn := map[string]any{"message": message, "tree": tree.SHA, "parents": []string{}}
	if err := c.do(ctx, http.MethodPost, c.repoPath("/git/commits"), commitIn, &cmt); err != nil {
		return err
	}
	return c.do(ctx, http.MethodPost, c.repoPath("/git/refs"), map[string]string{"ref": "refs/heads/" + branch, "sha": cmt.SHA}, nil)
}
