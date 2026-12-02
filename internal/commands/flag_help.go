package commands

import (
	"regexp"
	"strings"

	"github.com/spf13/cobra"
)

type specFieldHelp struct {
	Description string
	Enum        []string
}

var (
	parenthetical = regexp.MustCompile(`\s*\([^)]*\)`)
	formatHints   = []string{"comma-separated", "YYYY-MM-DD", "ISO 8601", "JSON", "required", "max "}
)

// applySpecFlagHelp fills flag help from the API spec (specFlagHelp, written by
// `make flag-help`). Help that only repeats the flag's name is replaced by the
// field's description, keeping format hints such as "(comma-separated)", and
// fixed-value fields get their valid options. Hand-written help stays.
func applySpecFlagHelp(root *cobra.Command) {
	for path, flags := range specFlagHelp {
		cmd, _, err := root.Find(strings.Fields(path))
		if err != nil || cmd == root {
			continue
		}
		for name, help := range flags {
			flag := cmd.Flags().Lookup(name)
			if flag == nil {
				continue
			}
			if help.Description != "" && nameOnlyHelp(name, flag.Usage) {
				flag.Usage = help.Description + keptHints(flag.Usage, help.Description)
			}
			if len(help.Enum) > 0 && flag.Value.Type() != "bool" && !listsAll(flag.Usage, help.Enum) {
				base := strings.TrimSpace(flag.Usage)
				if !strings.HasSuffix(base, ".") && !strings.HasSuffix(base, ")") {
					base += "."
				}
				flag.Usage = base + " Valid options: " + strings.Join(help.Enum, ", ") + "."
			}
		}
	}
}

// nameOnlyHelp reports whether usage says nothing beyond the flag's own name,
// like "Priority" for --priority or "Filter by vessel ID" for --vessel-id.
func nameOnlyHelp(name, usage string) bool {
	text := strings.ToLower(parenthetical.ReplaceAllString(usage, ""))
	text = strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(text, "filter by ")), ".")
	return text == strings.ReplaceAll(name, "-", " ")
}

func keptHints(usage, description string) string {
	var kept []string
	for _, hint := range parenthetical.FindAllString(usage, -1) {
		hint = strings.TrimSpace(hint)
		inner := strings.ToLower(strings.Trim(hint, "()"))
		if strings.Contains(strings.ToLower(description), inner) {
			continue
		}
		for _, format := range formatHints {
			if strings.Contains(inner, strings.ToLower(format)) {
				kept = append(kept, hint)
				break
			}
		}
	}
	if len(kept) == 0 {
		return ""
	}
	return " " + strings.Join(kept, " ")
}

func listsAll(usage string, values []string) bool {
	for _, value := range values {
		if !strings.Contains(usage, value) {
			return false
		}
	}
	return true
}
