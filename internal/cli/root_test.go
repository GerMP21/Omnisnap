package cli

import (
	"bytes"
	"flag"
	"strings"
	"testing"

	"github.com/GerMP21/Omnisnap/internal/triage"
)

func TestMainExitCodesAndOutput(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string // substring; "" means stdout must be empty
		wantStderr string // substring; "" means stderr must be empty
	}{
		{
			name:       "version prints the version",
			args:       []string{"omnisnap", "version"},
			wantCode:   ExitOK,
			wantStdout: "omnisnap " + Version + "\nschemas: capture/1 config/1 findings/1 host/1 job/1 progress/1 summary/1\nmodel: " + triage.ModelVersion() + "\n",
		},
		{
			name:       "no arguments is a usage error",
			args:       []string{"omnisnap"},
			wantCode:   ExitUsage,
			wantStderr: "usage: omnisnap",
		},
		{
			name:       "unknown command is a usage error",
			args:       []string{"omnisnap", "frobnicate"},
			wantCode:   ExitUsage,
			wantStderr: `unknown command "frobnicate"`,
		},
		{
			name:       "version takes no arguments",
			args:       []string{"omnisnap", "version", "extra"},
			wantCode:   ExitUsage,
			wantStderr: "version takes no arguments",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := Main(tt.args, &stdout, &stderr)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d", code, tt.wantCode)
			}
			assertOutput(t, "stdout", stdout.String(), tt.wantStdout)
			assertOutput(t, "stderr", stderr.String(), tt.wantStderr)
		})
	}
}

func assertOutput(t *testing.T, stream, got, want string) {
	t.Helper()
	if want == "" {
		if got != "" {
			t.Errorf("%s = %q, want empty", stream, got)
		}
		return
	}
	if !strings.Contains(got, want) {
		t.Errorf("%s = %q, want it to contain %q", stream, got, want)
	}
}

// Backlog B24: every command answers --help and -h, also after other
// arguments, with its usage on stdout and exit 0, before any discovery or
// launch (a discovery here panics, which would exit 4).
func TestEveryCommandAnswersHelp(t *testing.T) {
	cmds := [][]string{{"run"}, {"report"}, {"merge"}, {"comment"}, {"browsers"}, {"check-fonts"}, {"warm"},
		{"install"}, {"uninstall"}, {"version"}, {"https://example.com/"}, {"help"}}
	var cases [][]string
	for _, c := range cmds {
		cases = append(cases, append(append([]string{}, c...), "--help"), append(append([]string{}, c...), "-h"))
	}
	cases = append(cases,
		[]string{"run", "job.json", "--help"},
		[]string{"warm", "brave", "--help"},
		[]string{"merge", "a", "b", "-o", "m", "-h"},
		[]string{"install", "firefox", "--channel", "esr", "--help"},
		[]string{"https://example.com/", "--out", "x", "--help"},
		[]string{"-h"}, []string{"--help"})
	for _, args := range cases {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			m := &fakeMachine{panicOn: true}
			code, stdout, stderr := run(t, m, args...)
			if code != ExitOK {
				t.Fatalf("exit %d, stderr %q; want 0", code, stderr)
			}
			if stderr != "" {
				t.Errorf("stderr %q; want empty", stderr)
			}
			want := commandUsage(args[0])
			if stdout != want {
				t.Errorf("stdout %q; want the usage of %q", stdout, args[0])
			}
			if args[0] != "help" && !strings.HasPrefix(args[0], "-") && !strings.Contains(args[0], "://") &&
				!strings.HasPrefix(stdout, "usage: omnisnap "+args[0]) {
				t.Errorf("stdout %q; want the %s usage, not the top-level one", stdout, args[0])
			}
			if len(m.launched) != 0 {
				t.Errorf("launched %v for --help", m.launched)
			}
		})
	}
}

// The usage names every flag a command accepts: the flag sets of run/<url>
// and comment, and the flags the hand-written parsers read.
func TestUsageListsEveryFlag(t *testing.T) {
	has := func(cmd, flag string) {
		t.Helper()
		u := commandUsage(cmd)
		if !strings.Contains(u, "--"+flag) && !strings.Contains(u, "-"+flag+" ") {
			t.Errorf("%s usage does not list -%s:\n%s", cmd, flag, u)
		}
		if !strings.Contains(usage, "--"+flag) && !strings.Contains(usage, "-"+flag+" ") {
			t.Errorf("the top-level usage does not list -%s", flag)
		}
	}
	runFlags(&options{}).VisitAll(func(f *flag.Flag) { has("run", f.Name) })
	fs, _, _, _ := commentFlags()
	fs.VisitAll(func(f *flag.Flag) { has("comment", f.Name) })
	for cmd, flags := range map[string][]string{
		"merge":     {"o", "rename-hosts"},
		"install":   {"channel", "version"},
		"uninstall": {"channel"},
		"browsers":  {"json"},
	} {
		for _, f := range flags {
			has(cmd, f)
		}
	}
}
