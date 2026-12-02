package commands

import (
	"fmt"

	"github.com/MobileOps-Team/mobileops-cli/internal/client"
	"github.com/MobileOps-Team/mobileops-cli/internal/envelope"
	"github.com/MobileOps-Team/mobileops-cli/internal/formatter"
	"github.com/spf13/cobra"
)

var resourceLinksCmd = &cobra.Command{
	Use:   "resource-links",
	Short: "See and change the records linked to a record (e.g. work requests attached to a form instance)",
}

var resourceLinksListCmd = &cobra.Command{
	Use:   "list",
	Short: "List a record's links: its project, form instance and routine, and the records attached to it",
	RunE:  runResourceLinksList,
}

var resourceLinksCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Attach a record to a form instance (moves it if it is attached to another one)",
	RunE:  runResourceLinksCreate,
}

var resourceLinksDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Detach a record from a form instance (neither record is deleted)",
	RunE:  runResourceLinksDelete,
}

var resourceLinkGetCommands = map[string]string{
	"WorkRequest":       "work-requests",
	"Deficiency":        "deficiencies",
	"Observation":       "observations",
	"Nonconformity":     "nonconformities",
	"MaintenanceReport": "maintenance-reports",
	"PartRequest":       "part-requests",
}

func addResourceLinkWriteFlags(cmd *cobra.Command) {
	cmd.Flags().String("relation", "form_instance_resources", "Relation")
	cmd.Flags().String("parent-type", "FormInstance", "Type of the parent record")
	cmd.Flags().String("parent-id", "", "ID of the parent record (a 24-character hex ObjectId)")
	cmd.Flags().String("child-type", "", "Type of the attached record: MaintenanceReport, WorkRequest, Deficiency, ServiceOrder, Observation, Nonconformity or PartRequest")
	cmd.Flags().String("child-id", "", "ID of the attached record (a 24-character hex ObjectId)")
	cmd.MarkFlagRequired("parent-id")
	cmd.MarkFlagRequired("child-type")
	cmd.MarkFlagRequired("child-id")
}

func init() {
	resourceLinksListCmd.Flags().String("type", "", "Type")
	resourceLinksListCmd.Flags().String("id", "", "ID")
	resourceLinksListCmd.MarkFlagRequired("type")
	resourceLinksListCmd.MarkFlagRequired("id")

	addResourceLinkWriteFlags(resourceLinksCreateCmd)
	addResourceLinkWriteFlags(resourceLinksDeleteCmd)
	addYesFlag(resourceLinksDeleteCmd)

	resourceLinksCmd.AddCommand(resourceLinksListCmd)
	resourceLinksCmd.AddCommand(resourceLinksCreateCmd)
	resourceLinksCmd.AddCommand(resourceLinksDeleteCmd)
}

func runResourceLinksList(cmd *cobra.Command, args []string) error {
	c, err := client.New("", "", "", envFlag)
	if err != nil {
		return handleClientError(err)
	}

	recordType, _ := cmd.Flags().GetString("type")
	id, _ := cmd.Flags().GetString("id")
	response, err := c.Get("resource-links", map[string]string{"type": recordType, "id": id})
	if err != nil {
		return handleClientError(err)
	}

	count := 0
	var breadcrumbs []string
	groups, _ := response["associated"].([]interface{})
	for _, g := range groups {
		group, _ := g.(map[string]interface{})
		items, _ := group["items"].([]interface{})
		count += len(items)
		for _, i := range items {
			item, _ := i.(map[string]interface{})
			itemType, _ := item["type"].(string)
			if resource, ok := resourceLinkGetCommands[itemType]; ok && len(breadcrumbs) < 3 {
				breadcrumbs = append(breadcrumbs, fmt.Sprintf("mobileops %s get %v", resource, item["id"]))
			}
		}
	}

	env := envelope.Wrap(response, fmt.Sprintf("%s %s has %d attached records", recordType, id, count), breadcrumbs)
	formatter.Output(env, jsonOutput)
	return nil
}

func resourceLinkFlags(cmd *cobra.Command) (relation, parentType, parentID, childType, childID string) {
	relation, _ = cmd.Flags().GetString("relation")
	parentType, _ = cmd.Flags().GetString("parent-type")
	parentID, _ = cmd.Flags().GetString("parent-id")
	childType, _ = cmd.Flags().GetString("child-type")
	childID, _ = cmd.Flags().GetString("child-id")
	return
}

func resourceLinkBody(cmd *cobra.Command) map[string]interface{} {
	relation, parentType, parentID, childType, childID := resourceLinkFlags(cmd)
	return map[string]interface{}{
		"relation": relation,
		"parent":   map[string]interface{}{"type": parentType, "id": parentID},
		"child":    map[string]interface{}{"type": childType, "id": childID},
	}
}

func resourceLinkResult(cmd *cobra.Command, response map[string]interface{}, action string) {
	_, parentType, parentID, childType, childID := resourceLinkFlags(cmd)
	summary := fmt.Sprintf(action, childType+" "+childID, parentType+" "+parentID)
	env := envelope.Wrap(response, summary, []string{
		fmt.Sprintf("mobileops resource-links list --type %s --id %s", parentType, parentID),
	})
	formatter.Output(env, jsonOutput)
}

func runResourceLinksCreate(cmd *cobra.Command, args []string) error {
	c, err := client.New("", "", "", envFlag)
	if err != nil {
		return handleClientError(err)
	}

	response, err := c.Post("resource-links", resourceLinkBody(cmd))
	if err != nil {
		return handleClientError(err)
	}

	resourceLinkResult(cmd, response, "Linked %s to %s")
	return nil
}

func runResourceLinksDelete(cmd *cobra.Command, args []string) error {
	c, err := client.New("", "", "", envFlag)
	if err != nil {
		return handleClientError(err)
	}

	_, parentType, parentID, childType, childID := resourceLinkFlags(cmd)
	if err := confirmDelete(cmd, fmt.Sprintf("the link between %s %s and %s %s", childType, childID, parentType, parentID)); err != nil {
		return handleClientError(err)
	}

	response, err := c.DeleteWithBody("resource-links", resourceLinkBody(cmd))
	if err != nil {
		return handleClientError(err)
	}

	resourceLinkResult(cmd, response, "Unlinked %s from %s")
	return nil
}
