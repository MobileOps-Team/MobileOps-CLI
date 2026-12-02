package commands

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/MobileOps-Team/mobileops-cli/internal/client"
	"github.com/MobileOps-Team/mobileops-cli/internal/config"
)

// POSTs that only read, so --dry-run still sends them.
var readOnlyPosts = map[string]bool{
	"POST /events/search":            true,
	"POST /jobs/vessel-availability": true,
	"POST /jobs/job-export":          true,
}

func TestMain(m *testing.M) {
	exit = func(int) {}
	addNameFlags(rootCmd)
	stdinIsTerminal = func() bool { return false }
	rootCmd.SilenceErrors = true
	rootCmd.SilenceUsage = true
	os.Exit(m.Run())
}

func fakeAPI(t *testing.T) *[]string {
	t.Helper()
	return fakeAPIWithWriteStatus(t, http.StatusOK)
}

func fakeAPIWithWriteStatus(t *testing.T, writeStatus int) *[]string {
	t.Helper()
	var seen []string
	serveFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Method+" "+templatePath(strings.TrimPrefix(r.URL.Path, "/api")))
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodGet {
			w.WriteHeader(writeStatus)
		}
		fmt.Fprint(w, `{"data":[],"total":0,"has_more":false,"jobs":[]}`)
	})
	return &seen
}

// serveFakeAPI points the CLI at handler for the rest of the test.
func serveFakeAPI(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("MOBILEOPS_ENV", config.EnvTest)
	t.Setenv("MOBILEOPS_SKIP_VERSION_CHECK", "1")
	t.Setenv("MOBILEOPS_AUTO_UPDATE", "0")
	if err := config.Save(srv.URL, "test-access", "test-secret", config.EnvTest); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { client.DryRun, jsonOutput = false, false })
}

// runCLI runs args from a clean flag state and returns what it printed.
func runCLI(t *testing.T, path string, args ...string) (string, error) {
	t.Helper()
	cmd := findCommand(rootCmd, path)
	resetFlags(cmd)
	client.DryRun, jsonOutput = false, false
	defer resetFlags(cmd)

	out, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}
	realStdout := os.Stdout
	os.Stdout = out
	rootCmd.SetArgs(args)
	runErr := rootCmd.Execute()
	os.Stdout = realStdout
	printed, _ := os.ReadFile(out.Name())
	return string(printed), runErr
}

func without(args []string, drop string) []string {
	var out []string
	for _, a := range args {
		if a != drop {
			out = append(out, a)
		}
	}
	return out
}

func sentDeletes(seen []string) int {
	n := 0
	for _, op := range seen {
		if strings.HasPrefix(op, "DELETE ") {
			n++
		}
	}
	return n
}

func TestDeleteCommandsNeedConfirmation(t *testing.T) {
	seen := fakeAPI(t)
	for path, ops := range apiCoverage {
		if !strings.HasPrefix(ops[0], "DELETE ") {
			continue
		}
		cmd := findCommand(rootCmd, path)
		args := argsWithEveryFlag(cmd, path)

		start := len(*seen)
		out, err := runCLI(t, path, without(args, "--yes=true")...)
		if err == nil || sentDeletes((*seen)[start:]) > 0 {
			t.Errorf("%s ran without --yes outside a terminal; call confirmDelete and addYesFlag", path)
		} else if !strings.Contains(out, "--yes") {
			t.Errorf("%s refusal does not say how to confirm: %s", path, out)
		}

		start = len(*seen)
		if _, err := runCLI(t, path, args...); err != nil || sentDeletes((*seen)[start:]) != 1 {
			t.Errorf("%s --yes did not send one DELETE (err %v, sent %v)", path, err, (*seen)[start:])
		}
	}
}

func TestDeleteAsksInATerminal(t *testing.T) {
	seen := fakeAPI(t)
	stdinIsTerminal = func() bool { return true }
	t.Cleanup(func() { stdinIsTerminal = func() bool { return false }; confirmInput = os.Stdin })

	for answer, wantSent := range map[string]int{"y\n": 1, "yes\n": 1, "n\n": 0, "\n": 0} {
		confirmInput = strings.NewReader(answer)
		start := len(*seen)
		_, err := runCLI(t, "shifts delete", "shifts", "delete", "abc123", "--json")
		if got := sentDeletes((*seen)[start:]); got != wantSent || (wantSent == 0) != (err != nil) {
			t.Errorf("answer %q: sent %d deletes (want %d), err %v", answer, got, wantSent, err)
		}
	}
}

func TestDryRunSendsNoWrites(t *testing.T) {
	seen := fakeAPI(t)
	for _, path := range leafCommandPaths(rootCmd) {
		if nonAPICommands[path] {
			continue
		}
		cmd := findCommand(rootCmd, path)
		start := len(*seen)
		out, err := runCLI(t, path, append(argsWithEveryFlag(cmd, path), "--dry-run")...)
		if err != nil {
			t.Errorf("%s --dry-run failed: %v", path, err)
			continue
		}
		wrote := false
		for _, op := range (*seen)[start:] {
			if !strings.HasPrefix(op, "GET ") && !readOnlyPosts[op] {
				t.Errorf("%s --dry-run sent %s", path, op)
			}
		}
		for _, op := range apiCoverage[path] {
			wrote = wrote || (!strings.HasPrefix(op, "GET ") && !readOnlyPosts[op])
		}
		if wrote && !strings.Contains(out, `"dry_run": true`) {
			t.Errorf("%s --dry-run did not print the request it would send: %s", path, out)
		}
	}
}

func TestDryRunPrintsTheRequest(t *testing.T) {
	seen := fakeAPI(t)
	args := []string{"shifts", "create", "--user-id", "u1", "--from", "2026-10-01T06:00:00Z", "--to", "2026-10-15T06:00:00Z", "--dry-run"}

	out, err := runCLI(t, "shifts create", append(args, "--json")...)
	if err != nil || len(*seen) != 0 {
		t.Fatalf("err %v, sent %v", err, *seen)
	}
	var env struct {
		Data struct {
			DryRun bool                              `json:"dry_run"`
			Method string                            `json:"method"`
			Path   string                            `json:"path"`
			Body   map[string]map[string]interface{} `json:"body"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if !env.Data.DryRun || env.Data.Method != "POST" || env.Data.Path != "/api/shifts" || env.Data.Body["shift"]["user_id"] != "u1" {
		t.Errorf("unexpected dry run: %s", out)
	}

	out, _ = runCLI(t, "shifts create", args...)
	if !strings.Contains(out, "Dry run: POST /api/shifts was not sent") || !strings.Contains(out, `"user_id": "u1"`) {
		t.Errorf("unexpected text output: %s", out)
	}
}
