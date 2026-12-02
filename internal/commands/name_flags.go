package commands

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/MobileOps-Team/mobileops-cli/internal/client"
	"github.com/MobileOps-Team/mobileops-cli/internal/envelope"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

const nameFlagAnnotation = "mobileops_name_for"

type nameKind struct {
	label    string
	path     string
	listCmd  string
	getCmd   string
	example  string
	recNames func(rec map[string]interface{}) []string
}

var (
	vesselNames = nameKind{
		label: "vessel", path: "assets", listCmd: "vessels list", getCmd: "vessels get", example: "Harbor Star",
		recNames: func(rec map[string]interface{}) []string { return stringFields(rec, "name") },
	}
	userNames = nameKind{
		label: "crew member", path: "users", listCmd: "crew list", getCmd: "crew get", example: "Jane Doe",
		recNames: func(rec map[string]interface{}) []string {
			first, _ := rec["first_name"].(string)
			last, _ := rec["last_name"].(string)
			return append(stringFields(rec, "full_name"), strings.TrimSpace(first+" "+last))
		},
	}
	// nameKinds maps an ID flag to the records its name flag looks up.
	nameKinds = map[string]nameKind{
		"vessel-id":      vesselNames,
		"asset-id":       vesselNames,
		"user-id":        userNames,
		"assigned-to-id": userNames,
	}
)

const maxNamePages = 50

func stringFields(rec map[string]interface{}, keys ...string) []string {
	var out []string
	for _, k := range keys {
		if s, ok := rec[k].(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}

// addNameFlags gives every --vessel-id, --user-id (and similar) flag a name
// twin, --vessel "Harbor Star", resolved to the ID before the command runs.
func addNameFlags(root *cobra.Command) {
	var walk func(cmd *cobra.Command)
	walk = func(cmd *cobra.Command) {
		for _, child := range cmd.Commands() {
			walk(child)
		}
		for idFlag, kind := range nameKinds {
			id := cmd.LocalNonPersistentFlags().Lookup(idFlag)
			nameFlag := strings.TrimSuffix(idFlag, "-id")
			if id == nil || cmd.Flags().Lookup(nameFlag) != nil {
				continue
			}
			cmd.Flags().String(nameFlag, "", fmt.Sprintf("%s name instead of --%s, e.g. %q", capitalize(kind.label), idFlag, kind.example))
			cmd.Flags().SetAnnotation(nameFlag, nameFlagAnnotation, []string{idFlag})
			if _, required := id.Annotations[cobra.BashCompOneRequiredFlag]; required {
				delete(id.Annotations, cobra.BashCompOneRequiredFlag)
				cmd.MarkFlagsOneRequired(idFlag, nameFlag)
			}
		}
	}
	walk(root)
}

func isNameFlag(f *pflag.Flag) bool {
	_, ok := f.Annotations[nameFlagAnnotation]
	return ok
}

func capitalize(s string) string {
	return strings.ToUpper(s[:1]) + s[1:]
}

// resolveNameFlags looks up each name flag that was set and fills in its ID flag.
func resolveNameFlags(cmd *cobra.Command) error {
	var err error
	cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
		if err != nil || !isNameFlag(f) || !f.Changed {
			return
		}
		idFlag := f.Annotations[nameFlagAnnotation][0]
		if cmd.Flags().Changed(idFlag) {
			err = fmt.Errorf("pass --%s or --%s, not both", f.Name, idFlag)
			return
		}
		var c *client.Client
		if c, err = client.New("", "", "", envFlag); err != nil {
			return
		}
		var id string
		if id, err = resolveName(c, idFlag, f.Value.String()); err == nil {
			err = cmd.Flags().Set(idFlag, id)
		}
	})
	return err
}

// nameLookupError is a name that matched no record, or more than one.
type nameLookupError struct {
	message     string
	breadcrumbs []string
}

func (e *nameLookupError) Error() string { return e.message }

func resolveName(c *client.Client, idFlag, name string) (string, error) {
	kind := nameKinds[idFlag]
	want := normalizeName(name)
	var exact, near []map[string]interface{}
	for page := 1; page <= maxNamePages; page++ {
		resp, err := c.Get(kind.path, map[string]string{"page": strconv.Itoa(page), "limit": "100"})
		if err != nil {
			return "", err
		}
		records, _ := resp["data"].([]interface{})
		for _, r := range records {
			rec, ok := r.(map[string]interface{})
			if !ok {
				continue
			}
			switch nameMatch(want, kind.recNames(rec)) {
			case 2:
				exact = append(exact, rec)
			case 1:
				near = append(near, rec)
			}
		}
		more, ok := resp["has_more"].(bool)
		if (ok && !more) || (!ok && len(records) < 100) {
			break
		}
	}

	if active := activeOnly(exact); len(active) == 1 {
		exact = active
	}
	switch {
	case len(exact) == 1:
		return envelope.ExtractID(exact[0]), nil
	case len(exact) > 1:
		return "", lookupError(kind, exact, fmt.Sprintf("%d %ss are named %q: ", len(exact), kind.label, name), ". Pass --"+idFlag+" to pick one")
	case len(near) > 0:
		return "", lookupError(kind, near, fmt.Sprintf("No %s is named %q. Close matches: ", kind.label, name), ". Use the exact name, or pass --"+idFlag)
	default:
		return "", &nameLookupError{
			message:     fmt.Sprintf("No %s is named %q. Run `mobileops %s` to see the names", kind.label, name, kind.listCmd),
			breadcrumbs: []string{"mobileops " + kind.listCmd},
		}
	}
}

func lookupError(kind nameKind, recs []map[string]interface{}, before, after string) error {
	if len(recs) > 5 {
		recs = recs[:5]
	}
	var labels, breadcrumbs []string
	for _, rec := range recs {
		id := envelope.ExtractID(rec)
		label := fmt.Sprintf("%s (id %s", kind.recNames(rec)[0], id)
		if archived, _ := rec["archived"].(bool); archived {
			label += ", archived"
		}
		labels = append(labels, label+")")
		breadcrumbs = append(breadcrumbs, fmt.Sprintf("mobileops %s %s", kind.getCmd, id))
	}
	return &nameLookupError{message: before + strings.Join(labels, ", ") + after, breadcrumbs: breadcrumbs}
}

func activeOnly(recs []map[string]interface{}) []map[string]interface{} {
	var out []map[string]interface{}
	for _, rec := range recs {
		if archived, _ := rec["archived"].(bool); !archived {
			out = append(out, rec)
		}
	}
	return out
}

func normalizeName(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(s), " "))
}

// nameMatch is 2 for an exact (case- and space-insensitive) match, 1 for a
// close one (one contains the other, or a spelling slip), else 0.
func nameMatch(want string, names []string) int {
	best := 0
	for _, n := range names {
		n = normalizeName(n)
		switch {
		case n == "":
		case n == want:
			return 2
		case strings.Contains(n, want) || strings.Contains(want, n) || editDistance(n, want) <= 2:
			best = 1
		}
	}
	return best
}

func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}
