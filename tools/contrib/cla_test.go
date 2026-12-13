package main

import (
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
)

const repoRoot = "../.."

func TestCLADocumentMatchesItsVersion(t *testing.T) {
	got, err := claDocumentHash(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	if got != claSHA256 {
		t.Fatalf("%s has SHA-256 %s, but claSHA256 is %s: a changed text is a new CLA version (bump claVersion, claPhrase and claSHA256, and the version in the document)", claDocument, got, claSHA256)
	}
	b, err := os.ReadFile(filepath.Join(repoRoot, claDocument))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(b)
	for _, want := range []string{"Version " + claVersion + ",", "> " + claPhrase} {
		if !strings.Contains(doc, want) {
			t.Errorf("%s does not contain %q", claDocument, want)
		}
	}
}

func TestRequiredSigners(t *testing.T) {
	janeAcct := account{Login: "jane", ID: 10, Type: "User"}
	owner := account{Login: "owner", ID: 1, Type: "User"}
	bot := account{Login: "dependabot[bot]", ID: 49699333, Type: "Bot"}
	lookup := func(_ context.Context, login string) (account, error) {
		if login == "oldform" {
			return account{Login: "oldform", ID: 30, Type: "User"}, nil
		}
		return account{}, &apiError{Status: http.StatusNotFound}
	}
	commits := []commit{
		{SHA: "aaaaaaa1", Author: jane, AuthorAccount: &janeAcct,
			Message: "One\n\nCo-authored-by: Claude <noreply@anthropic.com>\nCo-authored-by: Rae <20+rae@users.noreply.github.com>\nCo-authored-by: Old <oldform@users.noreply.github.com>"},
		{SHA: "bbbbbbb2", Author: identity{Name: "Owner", Email: "owner@example.com"}, AuthorAccount: &owner},
		{SHA: "ccccccc3", Author: identity{Name: "Bot", Email: "x"}, AuthorAccount: &bot},
		{SHA: "ddddddd4", Author: claude},
		{SHA: "eeeeeee5", Author: identity{Name: "Nobody", Email: "nobody@example.com"},
			Message: "Two\n\nCo-authored-by: Jane Again <jane@example.com>\nCo-authored-by: Stranger <s@example.com>\nCo-authored-by: broken"},
	}
	opener := account{Login: "Zed", ID: 40, Type: "User"}
	signers, problems, err := requiredSigners(context.Background(), opener, commits, owner.ID, lookup)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, s := range signers {
		got = append(got, fmt.Sprintf("%s:%d", s.Login, s.ID))
	}
	if want := "jane:10 oldform:30 rae:20 Zed:40"; strings.Join(got, " ") != want {
		t.Errorf("signers = %s, want %s", strings.Join(got, " "), want)
	}
	wantProblems := []string{
		"commit ddddddd is authored by the automated identity Claude",
		"commit eeeeeee: the author's email <nobody@example.com> belongs to no GitHub account",
		`commit eeeeeee: malformed trailer "Co-authored-by: broken"`,
		"commit eeeeeee: the co-author Stranger <s@example.com> cannot be matched",
	}
	if len(problems) != len(wantProblems) {
		t.Fatalf("problems = %q, want %d", problems, len(wantProblems))
	}
	for i, w := range wantProblems {
		if !strings.Contains(problems[i], w) {
			t.Errorf("problem %d = %q, want it to contain %q", i, problems[i], w)
		}
	}
}

// fakeGitHub is an in-memory stand-in for the REST endpoints the checks use.
type fakeGitHub struct {
	t  *testing.T
	mu sync.Mutex

	pulls    map[int]map[string]any
	commits  map[int][]map[string]any
	users    map[string]account
	branches map[string]map[string][]byte // branch -> path -> content
	statuses []map[string]string
	comments map[int][]issueComment
	nextID   int64
	// conflicts is how many file writes to refuse with 409 first.
	conflicts int
	writes    int
}

func newFake(t *testing.T) (*fakeGitHub, *httptest.Server) {
	f := &fakeGitHub{t: t, pulls: map[int]map[string]any{}, commits: map[int][]map[string]any{},
		users: map[string]account{}, branches: map[string]map[string][]byte{}, comments: map[int][]issueComment{}, nextID: 100}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return f, srv
}

func blobSHA(b []byte) string { s := sha1.Sum(b); return hex.EncodeToString(s[:]) }

func (f *fakeGitHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Header.Get("Authorization") != "Bearer token" {
		http.Error(w, "no token", http.StatusUnauthorized)
		return
	}
	var in map[string]any
	if r.Body != nil {
		b, _ := io.ReadAll(r.Body)
		if len(b) > 0 {
			if err := json.Unmarshal(b, &in); err != nil {
				f.t.Errorf("bad request body %s: %v", b, err)
			}
		}
	}
	reply := func(code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	notFound := func() { reply(http.StatusNotFound, map[string]string{"message": "Not Found"}) }
	p := r.URL.Path
	const pre = "/repos/o/r"
	seg := strings.Split(strings.TrimPrefix(p, pre+"/"), "/")
	num := func(s string) int { n, _ := strconv.Atoi(s); return n }

	switch {
	case r.Method == "GET" && strings.HasPrefix(p, "/users/"):
		a, ok := f.users[strings.TrimPrefix(p, "/users/")]
		if !ok {
			notFound()
			return
		}
		reply(200, a)
	case r.Method == "GET" && len(seg) == 2 && seg[0] == "pulls":
		pr, ok := f.pulls[num(seg[1])]
		if !ok {
			notFound()
			return
		}
		reply(200, pr)
	case r.Method == "GET" && len(seg) == 3 && seg[0] == "pulls" && seg[2] == "commits":
		all := f.commits[num(seg[1])]
		page := num(r.URL.Query().Get("page"))
		lo, hi := (page-1)*100, page*100
		if lo > len(all) {
			lo = len(all)
		}
		if hi > len(all) {
			hi = len(all)
		}
		reply(200, all[lo:hi])
	case r.Method == "POST" && seg[0] == "statuses":
		st := map[string]string{"sha": seg[1]}
		for k, v := range in {
			st[k] = v.(string)
		}
		f.statuses = append(f.statuses, st)
		reply(201, st)
	case r.Method == "GET" && len(seg) == 3 && seg[0] == "issues" && seg[2] == "comments":
		reply(200, f.comments[num(seg[1])])
	case r.Method == "POST" && len(seg) == 3 && seg[0] == "issues" && seg[2] == "comments":
		f.nextID++
		c := issueComment{ID: f.nextID, Body: in["body"].(string), User: account{Login: "github-actions[bot]", ID: 41898282, Type: "Bot"}}
		f.comments[num(seg[1])] = append(f.comments[num(seg[1])], c)
		reply(201, c)
	case r.Method == "PATCH" && len(seg) == 3 && seg[0] == "issues" && seg[1] == "comments":
		id, _ := strconv.ParseInt(seg[2], 10, 64)
		for n, cs := range f.comments {
			for i := range cs {
				if cs[i].ID == id {
					f.comments[n][i].Body = in["body"].(string)
					reply(200, f.comments[n][i])
					return
				}
			}
		}
		notFound()
	case r.Method == "GET" && seg[0] == "branches":
		if _, ok := f.branches[seg[1]]; !ok {
			notFound()
			return
		}
		reply(200, map[string]string{"name": seg[1]})
	case r.Method == "GET" && seg[0] == "contents":
		files, ok := f.branches[r.URL.Query().Get("ref")]
		data, ok2 := files[strings.Join(seg[1:], "/")]
		if !ok || !ok2 {
			notFound()
			return
		}
		reply(200, map[string]string{"type": "file", "sha": blobSHA(data)})
	case r.Method == "GET" && seg[0] == "git" && seg[1] == "blobs":
		for _, files := range f.branches {
			for _, data := range files {
				if blobSHA(data) == seg[2] {
					reply(200, map[string]string{"encoding": "base64", "content": base64.StdEncoding.EncodeToString(data)})
					return
				}
			}
		}
		notFound()
	case r.Method == "PUT" && seg[0] == "contents":
		path := strings.Join(seg[1:], "/")
		files, ok := f.branches[in["branch"].(string)]
		if !ok {
			notFound()
			return
		}
		if f.conflicts > 0 {
			f.conflicts--
			reply(http.StatusConflict, map[string]string{"message": "is at another sha"})
			return
		}
		sha, _ := in["sha"].(string)
		if cur, exists := files[path]; exists != (sha != "") || (exists && blobSHA(cur) != sha) {
			reply(http.StatusConflict, map[string]string{"message": "sha mismatch"})
			return
		}
		data, err := base64.StdEncoding.DecodeString(in["content"].(string))
		if err != nil {
			f.t.Errorf("content is not base64: %v", err)
		}
		files[path] = data
		f.writes++
		reply(200, map[string]any{})
	case r.Method == "POST" && p == pre+"/git/trees":
		entry := in["tree"].([]any)[0].(map[string]any)
		reply(201, map[string]string{"sha": "tree:" + entry["path"].(string) + ":" + base64.StdEncoding.EncodeToString([]byte(entry["content"].(string)))})
	case r.Method == "POST" && p == pre+"/git/commits":
		if len(in["parents"].([]any)) != 0 {
			f.t.Errorf("the record branch must be an orphan, got parents %v", in["parents"])
		}
		reply(201, map[string]string{"sha": in["tree"].(string)})
	case r.Method == "POST" && p == pre+"/git/refs":
		branch := strings.TrimPrefix(in["ref"].(string), "refs/heads/")
		if _, ok := f.branches[branch]; ok {
			reply(http.StatusUnprocessableEntity, map[string]string{"message": "Reference already exists"})
			return
		}
		parts := strings.SplitN(in["sha"].(string), ":", 3)
		data, _ := base64.StdEncoding.DecodeString(parts[2])
		f.branches[branch] = map[string][]byte{parts[1]: data}
		f.writes++
		reply(201, map[string]any{})
	default:
		f.t.Errorf("unexpected request %s %s", r.Method, r.URL)
		notFound()
	}
}

func (f *fakeGitHub) lastStatus(t *testing.T, statusContext string) map[string]string {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	for i := len(f.statuses) - 1; i >= 0; i-- {
		if f.statuses[i]["context"] == statusContext {
			return f.statuses[i]
		}
	}
	t.Fatalf("no %q status was set", statusContext)
	return nil
}

func (f *fakeGitHub) record(t *testing.T) signatureFile {
	t.Helper()
	var sf signatureFile
	data, ok := f.branches[signaturesBranch][signaturesPath]
	if !ok {
		t.Fatalf("no %s on %s", signaturesPath, signaturesBranch)
	}
	if err := json.Unmarshal(data, &sf); err != nil {
		t.Fatal(err)
	}
	return sf
}

var (
	janeAccount = account{Login: "jane", ID: 10, Type: "User"}
	repoOwner   = account{Login: "o", ID: 1, Type: "User"}
)

func apiCommitJSON(sha, message string, author identity, acct *account) map[string]any {
	c := map[string]any{
		"sha": sha,
		"commit": map[string]any{
			"message":   message,
			"author":    map[string]string{"name": author.Name, "email": author.Email},
			"committer": map[string]string{"name": author.Name, "email": author.Email},
		},
	}
	if acct != nil {
		c["author"] = acct
	}
	return c
}

func prJSON(n int, user account, association string, commits int) map[string]any {
	return map[string]any{"number": n, "user": user, "author_association": association, "commits": commits, "head": map[string]string{"sha": "head" + strconv.Itoa(n)}}
}

func writeEvent(t *testing.T, ev map[string]any) string {
	t.Helper()
	ev["repository"] = map[string]any{"default_branch": "main", "owner": repoOwner}
	b, err := json.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "event.json")
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func testEnv(srv *httptest.Server, eventName, eventPath string) env {
	return env{API: srv.URL, Server: "https://github.com", Repo: "o/r", Token: "token",
		EventName: eventName, EventPath: eventPath, RunID: "7", Root: repoRoot}
}

func commentEvent(n int, user account, body string, id int64) map[string]any {
	return map[string]any{
		"issue":   map[string]any{"number": n, "pull_request": map[string]string{"url": "x"}},
		"comment": map[string]any{"id": id, "body": body, "html_url": fmt.Sprintf("https://github.com/o/r/pull/%d#issuecomment-%d", n, id), "created_at": "2026-12-13T10:00:00Z", "user": user},
	}
}

func TestCLASignInAComment(t *testing.T) {
	f, srv := newFake(t)
	pr := prJSON(5, janeAccount, "CONTRIBUTOR", 1)
	f.pulls[5] = pr
	f.commits[5] = []map[string]any{apiCommitJSON("1111111aaaa", "Fix\n\nSigned-off-by: Jane Doe <jane@example.com>", jane, &janeAccount)}
	ctx := context.Background()

	// Opened: Jane has not signed.
	if err := runCLA(ctx, testEnv(srv, "pull_request_target", writeEvent(t, map[string]any{"pull_request": pr})), io.Discard); err != nil {
		t.Fatal(err)
	}
	st := f.lastStatus(t, claContext)
	if st["state"] != "failure" || st["sha"] != "head5" || !strings.Contains(st["description"], "jane") {
		t.Fatalf("status after opening = %v", st)
	}
	if st["target_url"] != "https://github.com/o/r/actions/runs/7" {
		t.Errorf("target_url = %q", st["target_url"])
	}
	if len(f.comments[5]) != 1 || !strings.Contains(f.comments[5][0].Body, "- @jane") || !strings.Contains(f.comments[5][0].Body, claPhrase) {
		t.Fatalf("comments after opening = %+v", f.comments[5])
	}

	// Someone else's look-alike comment changes nothing.
	if err := runCLA(ctx, testEnv(srv, "issue_comment", writeEvent(t, commentEvent(5, janeAccount, "I agree", 200))), io.Discard); err != nil {
		t.Fatal(err)
	}
	if f.writes != 0 {
		t.Fatalf("a comment that is not the phrase wrote the record")
	}

	// Jane signs, with stray whitespace.
	if err := runCLA(ctx, testEnv(srv, "issue_comment", writeEvent(t, commentEvent(5, janeAccount, "  "+strings.ReplaceAll(claPhrase, " ", "  ")+"\n", 201))), io.Discard); err != nil {
		t.Fatal(err)
	}
	rec := f.record(t)
	if rec.Version != claVersion || rec.SHA256 != claSHA256 || rec.Document != claDocument {
		t.Errorf("record header = %+v", rec)
	}
	if len(rec.Signatures) != 1 {
		t.Fatalf("signatures = %+v", rec.Signatures)
	}
	want := signature{GitHubID: 10, Login: "jane", SignedAt: "2026-12-13T10:00:00Z", PullRequest: 5, CommentID: 201, CommentURL: "https://github.com/o/r/pull/5#issuecomment-201"}
	if rec.Signatures[0] != want {
		t.Errorf("signature = %+v, want %+v", rec.Signatures[0], want)
	}
	if st := f.lastStatus(t, claContext); st["state"] != "success" {
		t.Fatalf("status after signing = %v", st)
	}
	if len(f.comments[5]) != 1 || !strings.Contains(f.comments[5][0].Body, "has signed") {
		t.Fatalf("the comment was not updated: %+v", f.comments[5])
	}

	// Signing again records nothing new.
	if err := runCLA(ctx, testEnv(srv, "issue_comment", writeEvent(t, commentEvent(5, janeAccount, claPhrase, 202))), io.Discard); err != nil {
		t.Fatal(err)
	}
	if n := len(f.record(t).Signatures); n != 1 || f.writes != 1 {
		t.Fatalf("a second signature was written: %d signatures, %d writes", n, f.writes)
	}

	// A later pull request of Jane's passes at once, and posts no comment.
	pr2 := prJSON(6, janeAccount, "CONTRIBUTOR", 1)
	f.pulls[6] = pr2
	f.commits[6] = f.commits[5]
	if err := runCLA(ctx, testEnv(srv, "pull_request_target", writeEvent(t, map[string]any{"pull_request": pr2})), io.Discard); err != nil {
		t.Fatal(err)
	}
	if st := f.lastStatus(t, claContext); st["state"] != "success" || st["sha"] != "head6" {
		t.Fatalf("status of the second pull request = %v", st)
	}
	if len(f.comments[6]) != 0 {
		t.Errorf("a passing pull request got a comment: %+v", f.comments[6])
	}
}

func TestCLARetriesAConcurrentWrite(t *testing.T) {
	f, srv := newFake(t)
	other := signature{GitHubID: 99, Login: "other"}
	existing, _ := json.Marshal(signatureFile{Document: claDocument, Version: claVersion, SHA256: claSHA256, Signatures: []signature{other}})
	f.branches[signaturesBranch] = map[string][]byte{signaturesPath: existing}
	f.conflicts = 2
	gh := newClient(srv.URL, "o/r", "token")
	already, err := recordSignature(context.Background(), gh, signature{GitHubID: 10, Login: "jane"})
	if err != nil || already {
		t.Fatalf("recordSignature = %v, %v", already, err)
	}
	rec := f.record(t)
	if len(rec.Signatures) != 2 || rec.Signatures[0] != other || rec.Signatures[1].GitHubID != 10 {
		t.Fatalf("signatures = %+v", rec.Signatures)
	}
}

func TestCLARefusesARecordOfAnotherText(t *testing.T) {
	f, srv := newFake(t)
	stale, _ := json.Marshal(signatureFile{Document: claDocument, Version: claVersion, SHA256: "0000"})
	f.branches[signaturesBranch] = map[string][]byte{signaturesPath: stale}
	_, err := recordSignature(context.Background(), newClient(srv.URL, "o/r", "token"), signature{GitHubID: 10, Login: "jane"})
	if err == nil || !strings.Contains(err.Error(), "records version") {
		t.Fatalf("err = %v", err)
	}
}

func TestCLARefusesAChangedDocument(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, claDocument), []byte("a different text\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e := env{Root: root}
	err := runCLA(context.Background(), e, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "bump claVersion") {
		t.Fatalf("err = %v", err)
	}
}

func TestChecksExemptTheOwnerAndBots(t *testing.T) {
	f, srv := newFake(t)
	ctx := context.Background()
	owners := prJSON(7, repoOwner, "OWNER", 1)
	bots := prJSON(8, account{Login: "dependabot[bot]", ID: 49699333, Type: "Bot"}, "NONE", 1)
	for _, pr := range []map[string]any{owners, bots} {
		path := writeEvent(t, map[string]any{"pull_request": pr})
		if err := runCLA(ctx, testEnv(srv, "pull_request_target", path), io.Discard); err != nil {
			t.Fatal(err)
		}
		ok, err := runDCO(ctx, testEnv(srv, "pull_request_target", path), io.Discard)
		if err != nil || !ok {
			t.Fatalf("runDCO = %v, %v", ok, err)
		}
	}
	if len(f.statuses) != 4 {
		t.Fatalf("statuses = %v", f.statuses)
	}
	for _, st := range f.statuses {
		if st["state"] != "success" || !strings.HasPrefix(st["description"], "Not required") {
			t.Errorf("status = %v", st)
		}
	}
	if len(f.comments) != 0 {
		t.Errorf("an exempt pull request got a comment: %v", f.comments)
	}
}

func TestRunDCO(t *testing.T) {
	f, srv := newFake(t)
	pr := prJSON(9, janeAccount, "CONTRIBUTOR", 2)
	f.commits[9] = []map[string]any{
		apiCommitJSON("1111111aaaa", "Good\n\nSigned-off-by: Jane Doe <jane@example.com>", jane, &janeAccount),
		apiCommitJSON("2222222bbbb", "Bad", jane, &janeAccount),
	}
	summary := filepath.Join(t.TempDir(), "summary.md")
	e := testEnv(srv, "pull_request_target", writeEvent(t, map[string]any{"pull_request": pr}))
	e.Summary = summary
	var log strings.Builder
	ok, err := runDCO(context.Background(), e, &log)
	if err != nil || ok {
		t.Fatalf("runDCO = %v, %v", ok, err)
	}
	st := f.lastStatus(t, dcoContext)
	if st["state"] != "failure" || st["description"] != "1 of 2 commits fail the DCO check: see the run" {
		t.Errorf("status = %v", st)
	}
	if !strings.Contains(log.String(), "::error title=DCO 2222222::no Signed-off-by line") {
		t.Errorf("log = %s", log.String())
	}
	b, _ := os.ReadFile(summary)
	if !strings.Contains(string(b), "| `1111111` | signed off |") || !strings.Contains(string(b), "#signing-off-your-commits-dco") {
		t.Errorf("summary = %s", b)
	}

	// Fixed: both commits signed off.
	f.commits[9][1] = apiCommitJSON("3333333cccc", "Fixed\n\nSigned-off-by: Jane Doe <jane@example.com>", jane, &janeAccount)
	if ok, err := runDCO(context.Background(), e, io.Discard); err != nil || !ok {
		t.Fatalf("runDCO after the fix = %v, %v", ok, err)
	}
	if st := f.lastStatus(t, dcoContext); st["state"] != "success" {
		t.Errorf("status after the fix = %v", st)
	}
}

func TestPRCommitsRefusesWhatGitHubCannotList(t *testing.T) {
	_, srv := newFake(t)
	_, err := newClient(srv.URL, "o/r", "token").prCommits(context.Background(), 1, maxPRCommits+1)
	if err == nil || !strings.Contains(err.Error(), "more than the 250") {
		t.Fatalf("err = %v", err)
	}
}
