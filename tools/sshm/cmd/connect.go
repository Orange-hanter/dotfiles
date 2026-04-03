package cmd

import (
	"fmt"

	"github.com/Orange-hanter/dotfiles/tools/sshm/internal/config"
	sshutil "github.com/Orange-hanter/dotfiles/tools/sshm/internal/ssh"
	"github.com/spf13/cobra"
)

var connectCmd = &cobra.Command{
	Use:     "connect <name>",
	Aliases: []string{"ssh", "c"},
	Short:   "Connect to an SSH account",
	Long: `Open an SSH connection to a saved account.

Examples:
  sshm connect github
  sshm ssh myserver
  sshm c prod`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}

		a := cfg.Find(args[0])
		if a == nil {
			return fmt.Errorf("account %q not found — use 'sshm list' to see available accounts", args[0])
		}

		dry, _ := cmd.Flags().GetBool("dry-run")
		if dry {
			fmt.Println(sshutil.SSHCommand(a))
			return nil
		}

		fmt.Printf("Connecting to %s (%s@%s)...\n\n", a.Name, a.Username, a.Host)
		return sshutil.Connect(a)
	},
}

var agentCmd = &cobra.Command{
	Use:   "agent",
	Short: "Manage ssh-agent",
}

var agentListCmd = &cobra.Command{
	Use:   "list",
	Short: "List keys loaded in ssh-agent",
	RunE: func(cmd *cobra.Command, args []string) error {
		keys, err := sshutil.AgentKeys()
		if err != nil {
			return fmt.Errorf("ssh-agent not running or no identities: %w", err)
		}
		if len(keys) == 0 {
			fmt.Println("No keys loaded in ssh-agent.")
			fmt.Println("Use 'sshm agent add <name>' to load a key.")
			return nil
		}
		fmt.Printf("Keys in ssh-agent (%d):\n", len(keys))
		for _, k := range keys {
			fmt.Printf("  %s\n", k)
		}
		return nil
	},
}

var agentAddCmd = &cobra.Command{
	Use:   "add <name>",
	Short: "Add account key to ssh-agent",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		a := cfg.Find(args[0])
		if a == nil {
			return fmt.Errorf("account %q not found", args[0])
		}
		if a.KeyPath == "" {
			return fmt.Errorf("account %q has no key configured", a.Name)
		}
		if err := sshutil.AddToAgent(a.KeyPath); err != nil {
			return fmt.Errorf("adding key to agent: %w", err)
		}
		fmt.Printf("Key for %q added to ssh-agent.\n", a.Name)
		return nil
	},
}

var agentRemoveCmd = &cobra.Command{
	Use:   "remove <name>",
	Short: "Remove account key from ssh-agent",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		a := cfg.Find(args[0])
		if a == nil {
			return fmt.Errorf("account %q not found", args[0])
		}
		if a.KeyPath == "" {
			return fmt.Errorf("account %q has no key configured", a.Name)
		}
		if err := sshutil.RemoveFromAgent(a.KeyPath); err != nil {
			return fmt.Errorf("removing key from agent: %w", err)
		}
		fmt.Printf("Key for %q removed from ssh-agent.\n", a.Name)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(connectCmd)
	connectCmd.Flags().Bool("dry-run", false, "Print the ssh command without executing")

	rootCmd.AddCommand(agentCmd)
	agentCmd.AddCommand(agentListCmd, agentAddCmd, agentRemoveCmd)
}
