package commands

import (
	"github.com/MobileOps-Team/mobileops-cli/internal/client"
	"github.com/MobileOps-Team/mobileops-cli/internal/envelope"
	"github.com/MobileOps-Team/mobileops-cli/internal/formatter"
	"github.com/spf13/cobra"
)

var assetStatusHistoryCmd = &cobra.Command{
	Use:   "asset-status-history",
	Short: "List the statuses vessels have had over time",
}

var assetStatusHistoryListCmd = &cobra.Command{
	Use:   "list",
	Short: "List vessel status periods, newest first",
	Long: `List the statuses vessels have had, newest first. Each entry runs from
started_at to ended_at; ended_at is empty for a vessel's latest status.

With --from and --to, every status in effect during the window is listed,
including one set before the window opened.

A vessel with no entries has no recorded status changes; its current status is
on "mobileops vessels get".`,
	RunE: runAssetStatusHistoryList,
}

func init() {
	assetStatusHistoryListCmd.Flags().Int("page", 1, "Page number")
	assetStatusHistoryListCmd.Flags().Int("limit", 10, "Items per page (max 100)")
	assetStatusHistoryListCmd.Flags().String("vessel-id", "", "Filter by vessel ID")
	assetStatusHistoryListCmd.Flags().String("from", "", "Start of the window (ISO 8601, UTC without an offset); includes statuses already in effect")
	assetStatusHistoryListCmd.Flags().String("to", "", "End of the window (ISO 8601, UTC without an offset)")

	assetStatusHistoryCmd.AddCommand(assetStatusHistoryListCmd)
}

func runAssetStatusHistoryList(cmd *cobra.Command, args []string) error {
	c, err := client.New("", "", "", envFlag)
	if err != nil {
		return handleClientError(err)
	}

	params := paginationParams(cmd)
	listFilters(cmd, params, map[string]string{
		"vessel-id": "asset_id",
		"from":      "start_time",
		"to":        "end_time",
	})

	response, err := c.Get("asset-status-history", params)
	if err != nil {
		return handleClientError(err)
	}

	env := envelope.WrapCollection(response, "vessel status periods", []string{
		"mobileops vessels get <id>",
		"mobileops form-instances list",
	})
	formatter.Output(env, jsonOutput)
	return nil
}
