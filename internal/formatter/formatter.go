package formatter

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/MobileOps-Team/mobileops-cli/internal/envelope"
)

const maxColumns = 8
const maxValueLen = 30

// keyPriority lists the fields a person looks for first, so they make it into
// the maxColumns a table shows.
var keyPriority = rankKeys(
	"_id", "id", "tracking_id", "number",
	"name", "title", "first_name", "last_name", "email", "status",
	"user_name", "vessel_name", "asset_name", "customer_name", "component_name", "template_name",
	"start_date", "end_date", "date", "date_beginning", "date_ending", "due_date", "expire_date", "order_date",
	"started_at", "ended_at", "reading_at", "removed_at", "timestamp",
	"quantity", "level", "description",
)

func rankKeys(keys ...string) map[string]int {
	ranks := make(map[string]int, len(keys))
	for i, k := range keys {
		ranks[k] = i
	}
	return ranks
}

// Output renders an envelope to stdout in human or JSON mode.
func Output(env *envelope.Envelope, jsonMode bool) {
	if jsonMode {
		data, _ := json.MarshalIndent(env, "", "  ")
		fmt.Println(string(data))
		return
	}

	if !env.OK {
		fmt.Fprintf(os.Stderr, "Error: %s\n", env.Error)
		return
	}

	switch data := env.Data.(type) {
	case []interface{}:
		printTable(data)
		fmt.Println()
		fmt.Println(env.Summary)
	case map[string]interface{}:
		printRecord(data)
	default:
		fmt.Println(env.Summary)
	}

	printBreadcrumbs(env.Breadcrumbs)
}

func printTable(records []interface{}) {
	if len(records) == 0 {
		fmt.Println("No records found.")
		return
	}

	// Extract column names from first record
	first, ok := records[0].(map[string]interface{})
	if !ok {
		fmt.Println("No records found.")
		return
	}

	columns := orderedKeys(first, records)
	if len(columns) > maxColumns {
		columns = columns[:maxColumns]
	}

	// Build header
	headers := make([]string, len(columns))
	colWidths := make([]int, len(columns))
	for i, col := range columns {
		h := strings.ToUpper(strings.ReplaceAll(col, "_", " "))
		headers[i] = h
		colWidths[i] = len(h)
	}

	// Build rows and compute widths
	rows := make([][]string, len(records))
	for r, rec := range records {
		record, ok := rec.(map[string]interface{})
		if !ok {
			continue
		}
		row := make([]string, len(columns))
		for c, col := range columns {
			val := formatValue(record[col])
			val = truncate(val, maxValueLen)
			row[c] = val
			if len(val) > colWidths[c] {
				colWidths[c] = len(val)
			}
		}
		rows[r] = row
	}

	// Print separator
	printSep(colWidths)

	// Print header
	printRow(headers, colWidths)
	printSep(colWidths)

	// Print data rows
	for _, row := range rows {
		if row != nil {
			printRow(row, colWidths)
		}
	}

	printSep(colWidths)
}

func printSep(widths []int) {
	parts := make([]string, len(widths))
	for i, w := range widths {
		parts[i] = strings.Repeat("-", w+2)
	}
	fmt.Printf("+%s+\n", strings.Join(parts, "+"))
}

func printRow(cells []string, widths []int) {
	parts := make([]string, len(cells))
	for i, cell := range cells {
		parts[i] = fmt.Sprintf(" %-*s ", widths[i], cell)
	}
	fmt.Printf("|%s|\n", strings.Join(parts, "|"))
}

func printRecord(record map[string]interface{}) {
	if len(record) == 0 {
		fmt.Println("No record found.")
		return
	}

	keys := orderedKeys(record, nil)
	maxKeyLen := 0
	for _, k := range keys {
		if len(k) > maxKeyLen {
			maxKeyLen = len(k)
		}
	}

	for _, key := range keys {
		label := fmt.Sprintf("%-*s", maxKeyLen, key)
		val := formatValue(record[key])
		fmt.Printf("  %s  %s\n", label, val)
	}
}

func printBreadcrumbs(breadcrumbs []string) {
	if len(breadcrumbs) == 0 {
		return
	}
	fmt.Println()
	fmt.Println("Next:")
	for _, cmd := range breadcrumbs {
		fmt.Printf("  → %s\n", cmd)
	}
}

func truncate(s string, max int) string {
	if len(s) > max {
		return s[:max-3] + "..."
	}
	return s
}

func formatValue(v interface{}) string {
	switch val := v.(type) {
	case nil:
		return "-"
	case []interface{}:
		if len(val) == 0 {
			return "[]"
		}
		parts := make([]string, 0, 5)
		for i, item := range val {
			if i >= 5 {
				break
			}
			parts = append(parts, fmt.Sprintf("%v", item))
		}
		return strings.Join(parts, ", ")
	case map[string]interface{}:
		data, _ := json.Marshal(val)
		return string(data)
	default:
		return fmt.Sprintf("%v", val)
	}
}

// orderedKeys returns the record's keys in the same order on every run:
// keyPriority first, then the other plain fields, then IDs and audit fields,
// then nested values. A field counts as nested when any of records nests it, so
// a null in the first row doesn't move the column.
func orderedKeys(record map[string]interface{}, records []interface{}) []string {
	nested := map[string]bool{}
	for _, rec := range append([]interface{}{record}, records...) {
		fields, _ := rec.(map[string]interface{})
		for k, v := range fields {
			switch v.(type) {
			case []interface{}, map[string]interface{}:
				nested[k] = true
			}
		}
	}

	rank := func(key string) int {
		if r, ok := keyPriority[key]; ok {
			return r
		}
		switch {
		case nested[key]:
			return len(keyPriority) + 2
		case strings.HasSuffix(key, "_id"), key == "created_at", key == "updated_at":
			return len(keyPriority) + 1
		}
		return len(keyPriority)
	}

	keys := make([]string, 0, len(record))
	for k := range record {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if ri, rj := rank(keys[i]), rank(keys[j]); ri != rj {
			return ri < rj
		}
		return keys[i] < keys[j]
	})
	return keys
}
