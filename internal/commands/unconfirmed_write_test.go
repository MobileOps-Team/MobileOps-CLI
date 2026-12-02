package commands

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestCheckCommand(t *testing.T) {
	for path, want := range map[string]string{
		"/api/work-requests":           "mobileops work-requests list",
		"/api/shifts/abc":              "mobileops shifts get abc",
		"/api/users/u1":                "mobileops crew get u1",
		"/api/invoice-statements/inv1": "mobileops invoice-statements list",
		"/api/no-such-thing":           "",
	} {
		if got := checkCommand(path); got != want {
			t.Errorf("checkCommand(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestUnconfirmedWriteNamesTheCheck(t *testing.T) {
	seen := fakeAPIWithWriteStatus(t, http.StatusInternalServerError)

	for path, c := range map[string]struct {
		args  []string
		check string
	}{
		"work-requests create": {[]string{"work-requests", "create", "--vessel-id", "12", "--description", "Bilge pump", "--json"}, "mobileops work-requests list"},
		"shifts update":        {[]string{"shifts", "update", "abc", "--notes", "Crew change", "--json"}, "mobileops shifts get abc"},
	} {
		start := len(*seen)
		out, err := runCLI(t, path, c.args...)
		if err == nil || len((*seen)[start:]) != 1 {
			t.Errorf("%s: want one write and an error, got %v after %v", path, err, (*seen)[start:])
			continue
		}
		var env struct {
			Error       string   `json:"error"`
			Breadcrumbs []string `json:"breadcrumbs"`
		}
		if err := json.Unmarshal([]byte(out), &env); err != nil {
			t.Fatalf("%s: %v: %s", path, err, out)
		}
		if !strings.Contains(env.Error, "may have gone through. Check with `"+c.check+"`") || len(env.Breadcrumbs) != 1 || env.Breadcrumbs[0] != c.check {
			t.Errorf("%s: unexpected error envelope: %s", path, out)
		}
	}
}
