package commands

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/MobileOps-Team/mobileops-cli/internal/client"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

var (
	confirmInput    io.Reader = os.Stdin
	stdinIsTerminal           = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) }
)

func addYesFlag(cmd *cobra.Command) {
	cmd.Flags().Bool("yes", false, "Delete without asking. Required outside a terminal: agents pass it after the user confirms")
}

// confirmDelete asks before deleting what. Outside a terminal it refuses
// unless --yes is set. A --dry-run sends nothing, so it does not ask.
func confirmDelete(cmd *cobra.Command, what string) error {
	if yes, _ := cmd.Flags().GetBool("yes"); yes || client.DryRun {
		return nil
	}
	if !stdinIsTerminal() {
		return fmt.Errorf("%s was not deleted: a delete needs confirmation. Confirm with the user, then run the command again with --yes (add --dry-run to preview it)", what)
	}
	fmt.Fprintf(os.Stderr, "Delete %s? [y/N] ", what)
	answer, _ := bufio.NewReader(confirmInput).ReadString('\n')
	if answer = strings.ToLower(strings.TrimSpace(answer)); answer == "y" || answer == "yes" {
		return nil
	}
	return fmt.Errorf("%s was not deleted", what)
}
