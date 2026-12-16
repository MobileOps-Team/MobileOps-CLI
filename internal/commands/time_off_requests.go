package commands

import (
	"fmt"

	"github.com/MobileOps-Team/mobileops-cli/internal/client"
	"github.com/MobileOps-Team/mobileops-cli/internal/envelope"
	"github.com/MobileOps-Team/mobileops-cli/internal/formatter"
	"github.com/spf13/cobra"
)

var timeOffRequestsCmd = &cobra.Command{
	Use:   "time-off-requests",
	Short: "View crew time off requests and who agreed to cover them",
	Long: "View crew time off requests with the alternates asked to cover each one and\n" +
		"their answers. Requests of every status are included unless --status is set.\n" +
		"For scheduled work, use `shifts`.",
}

var timeOffRequestsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List time off requests, latest start first",
	RunE:  runTimeOffRequestsList,
}

var timeOffRequestsGetCmd = &cobra.Command{
	Use:   "get ID",
	Short: "Get a single time off request by ID",
	Args:  cobra.ExactArgs(1),
	RunE:  runTimeOffRequestsGet,
}

var timeOffRequestListFlags = map[string]string{
	"from":          "start_date",
	"to":            "end_date",
	"status":        "status",
	"user-id":       "user_id",
	"updated-since": "updated_since",
}

func init() {
	timeOffRequestsListCmd.Flags().Int("page", 1, "Page number")
	timeOffRequestsListCmd.Flags().Int("limit", 10, "Items per page (max 100)")
	timeOffRequestsListCmd.Flags().String("from", "", "Only requests whose last day off is on or after this date (YYYY-MM-DD)")
	timeOffRequestsListCmd.Flags().String("to", "", "Only requests whose first day off is on or before this date (YYYY-MM-DD)")
	timeOffRequestsListCmd.Flags().String("status", "", "Status")
	timeOffRequestsListCmd.Flags().String("user-id", "", "User ID")
	timeOffRequestsListCmd.Flags().String("updated-since", "", "Updated since")

	timeOffRequestsCmd.AddCommand(timeOffRequestsListCmd)
	timeOffRequestsCmd.AddCommand(timeOffRequestsGetCmd)
}

func runTimeOffRequestsList(cmd *cobra.Command, args []string) error {
	c, err := client.New("", "", "", envFlag)
	if err != nil {
		return handleClientError(err)
	}

	params := paginationParams(cmd)
	listFilters(cmd, params, timeOffRequestListFlags)

	response, err := c.Get("time-off-requests", params)
	if err != nil {
		return handleClientError(err)
	}

	breadcrumbs := collectionBreadcrumbs(response, "mobileops time-off-requests get %s", 3)
	env := envelope.WrapCollection(response, "time-off-requests", breadcrumbs)
	formatter.Output(env, jsonOutput)
	return nil
}

func runTimeOffRequestsGet(cmd *cobra.Command, args []string) error {
	id := args[0]
	c, err := client.New("", "", "", envFlag)
	if err != nil {
		return handleClientError(err)
	}

	response, err := c.Get(fmt.Sprintf("time-off-requests/%s", id), nil)
	if err != nil {
		return handleClientError(err)
	}

	breadcrumbs := []string{}
	if userID, ok := response["user_id"].(string); ok && userID != "" {
		breadcrumbs = append(breadcrumbs,
			fmt.Sprintf("mobileops crew get %s", userID),
			fmt.Sprintf("mobileops shifts list --user-id %s", userID),
		)
	}
	breadcrumbs = append(breadcrumbs, "mobileops time-off-requests list")

	env := envelope.WrapRecord(response, "TimeOffRequest", breadcrumbs)
	formatter.Output(env, jsonOutput)
	return nil
}
