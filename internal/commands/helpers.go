package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/MobileOps-Team/mobileops-cli/internal/client"
	"github.com/MobileOps-Team/mobileops-cli/internal/envelope"
	"github.com/MobileOps-Team/mobileops-cli/internal/formatter"
	"github.com/spf13/cobra"
)

var exit = os.Exit

// handleClientError prints client errors in a user-friendly way and exits.
// A write stopped by --dry-run is printed as the request it would send.
func handleClientError(err error) error {
	if dryRun, ok := err.(*client.DryRunRequest); ok {
		printDryRun(dryRun)
		return nil
	}
	message, breadcrumbs := err.Error(), []string(nil)
	if unconfirmed, ok := err.(*client.UnconfirmedWriteError); ok {
		message += ". Check what changed before running the command again, so it isn't done twice"
		if check := checkCommand(unconfirmed.Path); check != "" {
			message = fmt.Sprintf("%s. Check with `%s` before running the command again, so it isn't done twice", unconfirmed, check)
			breadcrumbs = []string{check}
		}
	}
	if lookup, ok := err.(*nameLookupError); ok {
		breadcrumbs = lookup.breadcrumbs
	}
	if jsonOutput {
		formatter.Output(envelope.WrapError(message, breadcrumbs), true)
	} else {
		fmt.Fprintln(os.Stderr, "Error:", message)
	}
	exit(1)
	return err
}

// checkCommand returns the command that reads back a write to path: `get ID`
// for a record, else the collection's `list`.
func checkCommand(path string) string {
	segs := strings.Split(strings.Trim(strings.TrimPrefix(path, "/api"), "/"), "/")
	if len(segs) == 2 {
		if name := commandFor("GET /" + segs[0] + "/{id}"); name != "" {
			return "mobileops " + name + " " + segs[1]
		}
	}
	if name := commandFor("GET /" + segs[0]); name != "" {
		return "mobileops " + name
	}
	return ""
}

func commandFor(op string) string {
	for name, ops := range apiCoverage {
		for _, o := range ops {
			if o == op {
				return name
			}
		}
	}
	return ""
}

func printDryRun(r *client.DryRunRequest) {
	summary := fmt.Sprintf("Dry run: %s %s was not sent. Run the command again without --dry-run to send it.", r.Method, r.Path)
	if jsonOutput {
		data := map[string]interface{}{"dry_run": true, "method": r.Method, "path": r.Path}
		if len(r.Query) > 0 {
			data["query"] = r.Query
		}
		if r.Body != nil {
			data["body"] = r.Body
		}
		formatter.Output(envelope.Wrap(data, summary, nil), true)
		return
	}
	fmt.Println(summary)
	for k, v := range r.Query {
		fmt.Printf("Query: %s=%s\n", k, v)
	}
	if r.Body != nil {
		body, _ := json.MarshalIndent(r.Body, "", "  ")
		fmt.Println(string(body))
	}
}

// collectionBreadcrumbs extracts IDs from the first N records in a collection response
// and formats them as breadcrumb commands.
func collectionBreadcrumbs(response map[string]interface{}, cmdTemplate string, max int) []string {
	data, ok := response["data"].([]interface{})
	if !ok || len(data) == 0 {
		return nil
	}

	limit := max
	if len(data) < limit {
		limit = len(data)
	}

	var breadcrumbs []string
	for i := 0; i < limit; i++ {
		record, ok := data[i].(map[string]interface{})
		if !ok {
			continue
		}
		id := envelope.ExtractID(record)
		if id != "" {
			breadcrumbs = append(breadcrumbs, fmt.Sprintf(cmdTemplate, id))
		}
	}
	return breadcrumbs
}

// bodyFromFlags builds a JSON body from string flags on a command.
// flagMap maps flag-name -> api_param_name.
func bodyFromFlags(cmd *cobra.Command, flagMap map[string]string) map[string]interface{} {
	body := make(map[string]interface{})
	for flag, param := range flagMap {
		if cmd.Flags().Changed(flag) {
			val, _ := cmd.Flags().GetString(flag)
			body[param] = val
		}
	}
	return body
}

// bodyFromBoolFlags adds boolean flags to an existing body.
func bodyFromBoolFlags(cmd *cobra.Command, body map[string]interface{}, flagMap map[string]string) {
	for flag, param := range flagMap {
		if cmd.Flags().Changed(flag) {
			val, _ := cmd.Flags().GetBool(flag)
			body[param] = val
		}
	}
}

// bodyFromArrayFlags adds array flags (comma-separated) to an existing body.
// An empty value sends an empty array, so `--flag ""` clears the field.
func bodyFromArrayFlags(cmd *cobra.Command, body map[string]interface{}, flagMap map[string]string) {
	for flag, param := range flagMap {
		if cmd.Flags().Changed(flag) {
			val, _ := cmd.Flags().GetString(flag)
			if strings.TrimSpace(val) == "" {
				body[param] = []string{}
				continue
			}
			parts := strings.Split(val, ",")
			for i := range parts {
				parts[i] = strings.TrimSpace(parts[i])
			}
			body[param] = parts
		}
	}
}

// wrapBody wraps the body in a resource key (e.g., {"asset": {...}}).
func wrapBody(key string, body map[string]interface{}) map[string]interface{} {
	if len(body) == 0 {
		return body
	}
	return map[string]interface{}{key: body}
}

func bodyFromJSONFlags(cmd *cobra.Command, body map[string]interface{}, flagMap map[string]string) error {
	for flag, param := range flagMap {
		if !cmd.Flags().Changed(flag) {
			continue
		}
		raw, _ := cmd.Flags().GetString(flag)
		var parsed interface{}
		if err := json.Unmarshal([]byte(raw), &parsed); err != nil {
			return fmt.Errorf("--%s must be valid JSON: %v", flag, err)
		}
		body[param] = parsed
	}
	return nil
}

func listFilters(cmd *cobra.Command, params map[string]string, flagMap map[string]string) {
	for flag, param := range flagMap {
		if v, _ := cmd.Flags().GetString(flag); v != "" {
			params[param] = v
		}
	}
}

// boolListFilters adds boolean query filters that were set explicitly, so
// `--archived=false` sends archived=false and an unset flag sends nothing.
func boolListFilters(cmd *cobra.Command, params map[string]string, flagMap map[string]string) {
	for flag, param := range flagMap {
		if cmd.Flags().Changed(flag) {
			val, _ := cmd.Flags().GetBool(flag)
			params[param] = strconv.FormatBool(val)
		}
	}
}
