package commands

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

type sentRequest struct {
	op    string
	query map[string]string
	body  map[string]interface{}
}

// fakeFleet answers /assets (two pages) and /users like a small company, and
// records every other request.
func fakeFleet(t *testing.T) *[]sentRequest {
	t.Helper()
	var sent []sentRequest
	serveFakeAPI(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/assets":
			if r.URL.Query().Get("page") == "1" {
				var filler []string
				for i := 1; i <= 100; i++ {
					filler = append(filler, fmt.Sprintf(`{"id":%d,"name":"Filler %03d"}`, 1000+i, i))
				}
				fmt.Fprintf(w, `{"data":[%s],"total":107,"has_more":true}`, strings.Join(filler, ","))
				return
			}
			fmt.Fprint(w, `{"data":[
				{"id":12,"name":"Harbor Star","archived":false},
				{"id":40,"name":"Harbor Spirit","archived":false},
				{"id":7,"name":"Tiger 1","archived":true},
				{"id":8,"name":"Tiger 1","archived":false},
				{"id":9,"name":"Tiger 2","archived":false},
				{"id":10,"name":"Tiger 2","archived":false},
				{"id":13,"name":"Gulf Runner","archived":false}
			],"total":107,"has_more":false}`)
		case "/api/users":
			fmt.Fprint(w, `{"data":[
				{"id":"u1","full_name":"Jane Doe","first_name":"Jane","last_name":"Doe"},
				{"id":"u2","first_name":"Ali","last_name":"Khan"}
			],"total":2,"has_more":false}`)
		default:
			req := sentRequest{op: r.Method + " " + strings.TrimPrefix(r.URL.Path, "/api"), query: map[string]string{}}
			for k := range r.URL.Query() {
				req.query[k] = r.URL.Query().Get(k)
			}
			_ = json.NewDecoder(r.Body).Decode(&req.body)
			sent = append(sent, req)
			fmt.Fprint(w, `{"data":[],"total":0,"has_more":false}`)
		}
	})
	return &sent
}

func TestEveryIDFlagHasANameFlag(t *testing.T) {
	for _, path := range leafCommandPaths(rootCmd) {
		cmd := findCommand(rootCmd, path)
		for idFlag := range nameKinds {
			if cmd.LocalFlags().Lookup(idFlag) != nil && cmd.Flags().Lookup(strings.TrimSuffix(idFlag, "-id")) == nil {
				t.Errorf("%s has --%s but no name flag", path, idFlag)
			}
		}
	}
}

func TestNameFlagsResolveToIDs(t *testing.T) {
	sent := fakeFleet(t)
	shift := []string{"--from", "2026-10-01T06:00:00Z", "--to", "2026-10-15T06:00:00Z", "--json"}

	for _, c := range []struct {
		path, want string
		args       []string
		got        func(sentRequest) string
	}{
		{"work-requests list", "12", []string{"work-requests", "list", "--vessel", "  harbor   STAR ", "--json"},
			func(r sentRequest) string { return r.query["vessel_id"] }},
		{"work-requests list", "8", []string{"work-requests", "list", "--vessel", "Tiger 1", "--json"},
			func(r sentRequest) string { return r.query["vessel_id"] }},
		{"shifts create", "u1", append([]string{"shifts", "create", "--user", "jane doe"}, shift...),
			func(r sentRequest) string { return fmt.Sprint(r.body["shift"].(map[string]interface{})["user_id"]) }},
		{"shifts create", "u2", append([]string{"shifts", "create", "--user", "Ali Khan"}, shift...),
			func(r sentRequest) string { return fmt.Sprint(r.body["shift"].(map[string]interface{})["user_id"]) }},
		{"position-reports create", "12", []string{"position-reports", "create", "--asset", "Harbor Star", "--latitude", "21.3", "--longitude", "-157.9", "--json"},
			func(r sentRequest) string { return fmt.Sprint(r.body["asset_id"]) }},
	} {
		start := len(*sent)
		if out, err := runCLI(t, c.path, c.args...); err != nil || len(*sent) != start+1 {
			t.Errorf("%v: err %v, sent %d requests: %s", c.args, err, len(*sent)-start, out)
			continue
		}
		if got := c.got((*sent)[start]); got != c.want {
			t.Errorf("%v: sent %q, want %q", c.args, got, c.want)
		}
	}
}

func TestNameFlagErrorsSayWhatToDo(t *testing.T) {
	sent := fakeFleet(t)

	for _, c := range []struct {
		args        []string
		message     string
		breadcrumbs []string
	}{
		{[]string{"--vessel", "Tiger 2"}, `2 vessels are named "Tiger 2": Tiger 2 (id 9), Tiger 2 (id 10). Pass --vessel-id to pick one`,
			[]string{"mobileops vessels get 9", "mobileops vessels get 10"}},
		{[]string{"--vessel", "Harbr Star"}, `No vessel is named "Harbr Star". Close matches: Harbor Star (id 12)`,
			[]string{"mobileops vessels get 12"}},
		{[]string{"--vessel", "Zephyr"}, "No vessel is named \"Zephyr\". Run `mobileops vessels list` to see the names",
			[]string{"mobileops vessels list"}},
		{[]string{"--vessel", "Harbor Star", "--vessel-id", "5"}, "pass --vessel or --vessel-id, not both", nil},
	} {
		start := len(*sent)
		out, err := runCLI(t, "work-requests list", append([]string{"work-requests", "list", "--json"}, c.args...)...)
		if err == nil || len(*sent) != start {
			t.Errorf("%v: want an error and no request, got %v after %d requests", c.args, err, len(*sent)-start)
			continue
		}
		var env struct {
			Error       string   `json:"error"`
			Breadcrumbs []string `json:"breadcrumbs"`
		}
		if err := json.Unmarshal([]byte(out), &env); err != nil {
			t.Fatalf("%v: %v: %s", c.args, err, out)
		}
		if !strings.Contains(env.Error, c.message) || strings.Join(env.Breadcrumbs, "|") != strings.Join(c.breadcrumbs, "|") {
			t.Errorf("%v: got %q %v", c.args, env.Error, env.Breadcrumbs)
		}
	}
}

func TestNameWithAPercentSign(t *testing.T) {
	fakeFleet(t)
	out, _ := runCLI(t, "work-requests list", "work-requests", "list", "--vessel", "Harbor Sta%d", "--json")
	if !strings.Contains(out, `No vessel is named \"Harbor Sta%d\". Close matches: Harbor Star (id 12)`) {
		t.Errorf("unexpected error: %s", out)
	}
}
