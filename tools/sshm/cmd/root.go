package cmd

import (
	"fmt"
	"os"

	"github.com/Orange-hanter/dotfiles/tools/sshm/internal/config"
	sshutil "github.com/Orange-hanter/dotfiles/tools/sshm/internal/ssh"
	"github.com/Orange-hanter/dotfiles/tools/sshm/internal/tui"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "sshm",
	Short: "SSH account manager with TUI",
	Long: `sshm — SSH account manager.

Manage SSH keys and connection profiles in one place.
Run without arguments to open the interactive TUI.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}

		target, err := tui.Run(cfg)
		if err != nil {
			return err
		}

		// If user pressed Enter/c in TUI — connect now
		if target != nil {
			fmt.Printf("Connecting to %s...\n", target.Name)
			return sshutil.Connect(target)
		}
		return nil
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
