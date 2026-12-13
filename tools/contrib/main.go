// Command contrib enforces Omnisnap's contribution rules on pull requests,
// from .github/workflows/contributions.yml:
//
//	go run ./tools/contrib dco   every commit carries the author's DCO sign-off
//	go run ./tools/contrib cla   everyone who contributed signed the CLA
//
// The workflow runs on pull_request_target and issue_comment, with a token
// that can write, so it runs this command from the base branch's checkout and
// never checks out, builds or runs the pull request's code: it reads the
// commits through GitHub's REST API. Each check sets a commit status on the
// pull request's head ("Omnisnap DCO", "Omnisnap CLA"), which branch
// protection can require; the CLA's status is updated when someone signs in a
// comment, which a job's own result could not be.
//
// Pull requests opened by the repository owner, who licenses the project and
// is not an inbound contributor, and by bots pass both checks without them.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// env is what the command reads from GitHub Actions' environment.
type env struct {
	API, Server, Repo, Token string
	EventName, EventPath     string
	Summary                  string // GITHUB_STEP_SUMMARY, may be empty
	RunID                    string
	Root                     string // the checkout, which holds CLA.md
}

func loadEnv() env {
	get := func(k, def string) string {
		if v := os.Getenv(k); v != "" {
			return v
		}
		return def
	}
	root, _ := os.Getwd()
	return env{
		API:       get("GITHUB_API_URL", "https://api.github.com"),
		Server:    get("GITHUB_SERVER_URL", "https://github.com"),
		Repo:      os.Getenv("GITHUB_REPOSITORY"),
		Token:     os.Getenv("GITHUB_TOKEN"),
		EventName: os.Getenv("GITHUB_EVENT_NAME"),
		EventPath: os.Getenv("GITHUB_EVENT_PATH"),
		Summary:   os.Getenv("GITHUB_STEP_SUMMARY"),
		RunID:     os.Getenv("GITHUB_RUN_ID"),
		Root:      root,
	}
}

func (e env) runURL() string {
	if e.RunID == "" {
		return ""
	}
	return fmt.Sprintf("%s/%s/actions/runs/%s", e.Server, e.Repo, e.RunID)
}

func (e env) blobURL(branch, path string) string {
	return fmt.Sprintf("%s/%s/blob/%s/%s", e.Server, e.Repo, branch, path)
}

// event is the part of a pull_request_target or issue_comment payload the
// checks read.
type event struct {
	PullRequest *pullRequest `json:"pull_request"`
	Issue       *struct {
		Number      int `json:"number"`
		PullRequest *struct {
			URL string `json:"url"`
		} `json:"pull_request"`
	} `json:"issue"`
	Comment *struct {
		ID        int64   `json:"id"`
		Body      string  `json:"body"`
		HTMLURL   string  `json:"html_url"`
		CreatedAt string  `json:"created_at"`
		User      account `json:"user"`
	} `json:"comment"`
	Repository struct {
		DefaultBranch string  `json:"default_branch"`
		Owner         account `json:"owner"`
	} `json:"repository"`
}

func loadEvent(path string) (event, error) {
	var ev event
	b, err := os.ReadFile(path)
	if err != nil {
		return ev, fmt.Errorf("contrib: read the event: %w", err)
	}
	if err := json.Unmarshal(b, &ev); err != nil {
		return ev, fmt.Errorf("contrib: decode the event: %w", err)
	}
	return ev, nil
}

// exemption says why a pull request needs neither check, or "".
func exemption(pr pullRequest) string {
	switch {
	case pr.AuthorAssociation == "OWNER":
		return "not required: opened by the repository owner"
	case pr.User.isBot():
		return "not required: opened by a bot"
	}
	return ""
}

func main() {
	if len(os.Args) != 2 || (os.Args[1] != "dco" && os.Args[1] != "cla") {
		fmt.Fprintln(os.Stderr, "usage: contrib dco|cla (run by .github/workflows/contributions.yml)")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	e := loadEnv()
	var err error
	ok := true
	if os.Args[1] == "dco" {
		ok, err = runDCO(ctx, e, os.Stdout)
	} else {
		err = runCLA(ctx, e, os.Stdout)
	}
	if err != nil {
		fmt.Fprintf(os.Stdout, "::error title=%s::%s\n", os.Args[1], oneLine(err.Error()))
		os.Exit(1)
	}
	if !ok {
		os.Exit(1)
	}
}

// runDCO checks every commit of the pull request in the event, sets the
// "Omnisnap DCO" status, and reports whether all of them passed.
func runDCO(ctx context.Context, e env, log io.Writer) (bool, error) {
	ev, err := loadEvent(e.EventPath)
	if err != nil {
		return false, err
	}
	if ev.PullRequest == nil {
		return false, fmt.Errorf("contrib: the dco check needs a pull request event, not %q", e.EventName)
	}
	pr := *ev.PullRequest
	gh := newClient(e.API, e.Repo, e.Token)
	if why := exemption(pr); why != "" {
		fmt.Fprintf(log, "DCO %s\n", why)
		writeSummary(e, "## DCO\n\n"+capitalize(why)+".\n")
		return true, gh.setStatus(ctx, pr.Head.SHA, "success", dcoContext, capitalize(why), e.runURL())
	}
	commits, err := gh.prCommits(ctx, pr.Number, pr.Commits)
	if err != nil {
		_ = gh.setStatus(ctx, pr.Head.SHA, "error", dcoContext, "The check could not list the commits", e.runURL())
		return false, err
	}
	var summary strings.Builder
	summary.WriteString("## DCO\n\n| Commit | Result |\n|---|---|\n")
	failed := 0
	for _, c := range commits {
		problems := dcoProblems(c)
		if len(problems) == 0 {
			fmt.Fprintf(&summary, "| `%s` | signed off |\n", c.short())
			continue
		}
		failed++
		for _, p := range problems {
			fmt.Fprintf(log, "::error title=DCO %s::%s\n", c.short(), oneLine(p))
		}
		fmt.Fprintf(&summary, "| `%s` | %s |\n", c.short(), mdCell(strings.Join(problems, "; ")))
	}
	state, desc := "success", fmt.Sprintf("All %d commits are signed off", len(commits))
	if failed > 0 {
		state, desc = "failure", fmt.Sprintf("%d of %d commits fail the DCO check: see the run", failed, len(commits))
		summary.WriteString("\nHow to fix it: [Signing off your commits (DCO)](" + e.blobURL(ev.Repository.DefaultBranch, "CONTRIBUTING.md") + "#signing-off-your-commits-dco).\n")
	}
	fmt.Fprintln(log, desc)
	writeSummary(e, summary.String())
	return failed == 0, gh.setStatus(ctx, pr.Head.SHA, state, dcoContext, desc, e.runURL())
}

const dcoContext = "Omnisnap DCO"

// runCLA records a signature posted in a comment, if the event is one, then
// checks the pull request and sets the "Omnisnap CLA" status. A pull request
// that lacks signatures is not an error: the status says so, and the command
// still exits 0, so the run does not stay red after the signatures arrive.
func runCLA(ctx context.Context, e env, log io.Writer) error {
	hash, err := claDocumentHash(e.Root)
	if err != nil {
		return err
	}
	if hash != claSHA256 {
		return fmt.Errorf("contrib: %s changed (SHA-256 %s, expected %s): a new text is a new CLA version, so bump claVersion, claPhrase and claSHA256 in tools/contrib/cla.go", claDocument, hash, claSHA256)
	}
	ev, err := loadEvent(e.EventPath)
	if err != nil {
		return err
	}
	gh := newClient(e.API, e.Repo, e.Token)

	var pr pullRequest
	switch {
	case ev.PullRequest != nil:
		pr = *ev.PullRequest
	case ev.Issue != nil && ev.Issue.PullRequest != nil && ev.Comment != nil:
		body := normalizeComment(ev.Comment.Body)
		isSignature := body == claPhrase
		if !isSignature && !strings.EqualFold(body, claRecheck) {
			fmt.Fprintln(log, "The comment is neither a signature nor a recheck: nothing to do")
			return nil
		}
		if pr, err = gh.pullRequest(ctx, ev.Issue.Number); err != nil {
			return err
		}
		if isSignature && !ev.Comment.User.isBot() {
			already, err := recordSignature(ctx, gh, signature{
				GitHubID:    ev.Comment.User.ID,
				Login:       ev.Comment.User.Login,
				SignedAt:    ev.Comment.CreatedAt,
				PullRequest: pr.Number,
				CommentID:   ev.Comment.ID,
				CommentURL:  ev.Comment.HTMLURL,
			})
			if err != nil {
				return err
			}
			if already {
				fmt.Fprintf(log, "%s had already signed CLA %s\n", ev.Comment.User.Login, claVersion)
			} else {
				fmt.Fprintf(log, "Recorded the CLA %s signature of %s\n", claVersion, ev.Comment.User.Login)
			}
		}
	default:
		fmt.Fprintf(log, "The %s event is not about a pull request: nothing to do\n", e.EventName)
		return nil
	}

	if why := exemption(pr); why != "" {
		fmt.Fprintf(log, "CLA %s\n", why)
		writeSummary(e, "## CLA\n\n"+capitalize(why)+".\n")
		return gh.setStatus(ctx, pr.Head.SHA, "success", claContext, capitalize(why), e.runURL())
	}
	if err := checkCLA(ctx, e, ev, gh, pr, log); err != nil {
		_ = gh.setStatus(ctx, pr.Head.SHA, "error", claContext, "The check failed to run: see the run", e.runURL())
		return err
	}
	return nil
}

func checkCLA(ctx context.Context, e env, ev event, gh *client, pr pullRequest, log io.Writer) error {
	commits, err := gh.prCommits(ctx, pr.Number, pr.Commits)
	if err != nil {
		return err
	}
	signers, problems, err := requiredSigners(ctx, pr.User, commits, ev.Repository.Owner.ID, gh.user)
	if err != nil {
		return err
	}
	record, _, _, err := loadSignatures(ctx, gh)
	if err != nil {
		return err
	}
	var unsigned []account
	for _, a := range signers {
		if !record.signed(a.ID) {
			unsigned = append(unsigned, a)
		}
	}

	branch := ev.Repository.DefaultBranch
	body := claComment(e.blobURL(branch, claDocument), e.blobURL(branch, "CLA-ENTITY.md"), unsigned, problems)
	if err := upsertComment(ctx, gh, pr.Number, body, len(unsigned) > 0 || len(problems) > 0); err != nil {
		return err
	}

	var summary strings.Builder
	summary.WriteString("## CLA\n\n| Contributor | Signed " + claVersion + " |\n|---|---|\n")
	for _, a := range signers {
		fmt.Fprintf(&summary, "| %s | %v |\n", mdCell(a.Login), record.signed(a.ID))
	}
	for _, p := range problems {
		fmt.Fprintf(&summary, "\n- %s", mdCell(p))
		fmt.Fprintf(log, "::warning title=CLA::%s\n", oneLine(p))
	}
	writeSummary(e, summary.String()+"\n")

	state, desc := "success", "Everyone who contributed has signed the CLA"
	switch {
	case len(unsigned) > 0:
		names := make([]string, len(unsigned))
		for i, a := range unsigned {
			names[i] = a.Login
		}
		state, desc = "failure", "Still to sign the CLA: "+strings.Join(names, ", ")
	case len(problems) > 0:
		state, desc = "failure", fmt.Sprintf("%d contributor problem(s) to fix: see the pull request comment", len(problems))
	}
	fmt.Fprintln(log, desc)
	return gh.setStatus(ctx, pr.Head.SHA, state, claContext, desc, e.runURL())
}

// upsertComment edits the check's earlier comment on the pull request, or
// posts one when create is set. Only a bot's comment carrying the marker
// counts as the check's own, so a person quoting the marker cannot take it
// over.
func upsertComment(ctx context.Context, gh *client, n int, body string, create bool) error {
	comments, err := gh.issueComments(ctx, n)
	if err != nil {
		return err
	}
	for _, c := range comments {
		if c.User.isBot() && strings.HasPrefix(c.Body, commentMarker) {
			if c.Body == body {
				return nil
			}
			return gh.updateComment(ctx, c.ID, body)
		}
	}
	if !create {
		return nil
	}
	return gh.createComment(ctx, n, body)
}

func writeSummary(e env, md string) {
	if e.Summary == "" {
		return
	}
	f, err := os.OpenFile(e.Summary, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer func() { _ = f.Close() }()
	_, _ = io.WriteString(f, md+"\n")
}

func oneLine(s string) string {
	return strings.NewReplacer("\r", " ", "\n", " ", "%", "%25").Replace(s)
}

func mdCell(s string) string {
	return strings.NewReplacer("|", `\|`, "\n", " ").Replace(s)
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
