package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Orange-hanter/dotfiles/tools/sshm/internal/config"
	"github.com/spf13/cobra"
)

var removeCmd = &cobra.Command{
	Use:     "remove <name>",
	Aliases: []string{"rm", "delete", "del"},
	Short:   "Remove an SSH account",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}

		name := args[0]
		a := cfg.Find(name)
		if a == nil {
			return fmt.Errorf("account %q not found", name)
		}

		force, _ := cmd.Flags().GetBool("force")
		if !force {
			fmt.Printf("Remove account %q (%s@%s)? [y/N] ", name, a.Username, a.Host)
			r := bufio.NewReader(os.Stdin)
			line, _ := r.ReadString('\n')
			if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "y") {
				fmt.Println("Cancelled.")
				return nil
			}
		}

		if err := cfg.Remove(name); err != nil {
			return err
		}
		if err := cfg.Save(); err != nil {
			return err
		}
		fmt.Printf("Account %q removed.\n", name)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(removeCmd)
	removeCmd.Flags().BoolP("force", "f", false, "Skip confirmation prompt")
}
