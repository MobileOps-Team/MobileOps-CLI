package commands

import (
	"fmt"

	"github.com/MobileOps-Team/mobileops-cli/internal/client"
	"github.com/MobileOps-Team/mobileops-cli/internal/envelope"
	"github.com/MobileOps-Team/mobileops-cli/internal/formatter"
	"github.com/spf13/cobra"
)

var manualsCmd = &cobra.Command{
	Use:   "manuals",
	Short: "View the Manuals & Docs library and download its files",
	Long: "View the company's Manuals & Docs library. File links from\n" +
		"`manuals attachments` expire after 15 minutes, so fetch a fresh one\n" +
		"each time a file is opened. Confidential files are never returned.",
}

var manualsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List manuals by name",
	RunE:  runManualsList,
}

var manualsGetCmd = &cobra.Command{
	Use:   "get ID",
	Short: "Get a single manual by ID",
	Args:  cobra.ExactArgs(1),
	RunE:  runManualsGet,
}

var manualsAttachmentsCmd = &cobra.Command{
	Use:   "attachments ID",
	Short: "List a manual's files with download links valid for 15 minutes",
	Args:  cobra.ExactArgs(1),
	RunE:  runManualsAttachments,
}

var manualListFlags = map[string]string{
	"category":      "category",
	"updated-since": "updated_since",
}

var manualAttachmentBoolFlags = map[string]string{
	"archived": "archived",
}

func init() {
	manualsListCmd.Flags().Int("page", 1, "Page number")
	manualsListCmd.Flags().Int("limit", 10, "Items per page (max 100)")
	manualsListCmd.Flags().String("category", "", "Category")
	manualsListCmd.Flags().String("updated-since", "", "Only manuals updated at or after this time (ISO 8601)")
	manualsAttachmentsCmd.Flags().Bool("archived", false, "Only archived files; --archived=false for only current files")

	manualsCmd.AddCommand(manualsListCmd)
	manualsCmd.AddCommand(manualsGetCmd)
	manualsCmd.AddCommand(manualsAttachmentsCmd)
}

func runManualsList(cmd *cobra.Command, args []string) error {
	c, err := client.New("", "", "", envFlag)
	if err != nil {
		return handleClientError(err)
	}

	params := paginationParams(cmd)
	listFilters(cmd, params, manualListFlags)

	response, err := c.Get("manuals", params)
	if err != nil {
		return handleClientError(err)
	}

	breadcrumbs := collectionBreadcrumbs(response, "mobileops manuals attachments %s", 3)
	env := envelope.WrapCollection(response, "manuals", breadcrumbs)
	formatter.Output(env, jsonOutput)
	return nil
}

func runManualsGet(cmd *cobra.Command, args []string) error {
	id := args[0]
	c, err := client.New("", "", "", envFlag)
	if err != nil {
		return handleClientError(err)
	}

	response, err := c.Get(fmt.Sprintf("manuals/%s", id), nil)
	if err != nil {
		return handleClientError(err)
	}

	env := envelope.WrapRecord(response, "Manual", []string{
		fmt.Sprintf("mobileops manuals attachments %s", id),
		"mobileops manuals list",
	})
	formatter.Output(env, jsonOutput)
	return nil
}

func runManualsAttachments(cmd *cobra.Command, args []string) error {
	id := args[0]
	c, err := client.New("", "", "", envFlag)
	if err != nil {
		return handleClientError(err)
	}

	params := map[string]string{}
	boolListFilters(cmd, params, manualAttachmentBoolFlags)

	response, err := c.Get(fmt.Sprintf("manuals/%s/attachments", id), params)
	if err != nil {
		return handleClientError(err)
	}

	env := envelope.WrapCollection(response, "attachments", []string{
		fmt.Sprintf("mobileops manuals get %s", id),
	})
	formatter.Output(env, jsonOutput)
	return nil
}
