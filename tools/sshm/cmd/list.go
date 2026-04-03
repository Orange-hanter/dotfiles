package cmd

import (
	"fmt"
	"strings"

	"github.com/Orange-hanter/dotfiles/tools/sshm/internal/config"
	sshutil "github.com/Orange-hanter/dotfiles/tools/sshm/internal/ssh"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List all SSH accounts",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}

		verbose, _ := cmd.Flags().GetBool("verbose")
		tag, _     := cmd.Flags().GetString("tag")

		accounts := cfg.Accounts
		if tag != "" {
			filtered := accounts[:0]
			for _, a := range accounts {
				for _, t := range a.Tags {
					if t == tag {
						filtered = append(filtered, a)
						break
					}
				}
			}
			accounts = filtered
		}

		if len(accounts) == 0 {
			fmt.Println("No accounts found. Use 'sshm add <name>' to add one.")
			return nil
		}

		// Column widths
		nameW, hostW := 4, 4
		for _, a := range accounts {
			if len(a.Name) > nameW {
				nameW = len(a.Name)
			}
			target := a.Host
			if a.Username != "" {
				target = a.Username + "@" + a.Host
			}
			if len(target) > hostW {
				hostW = len(target)
			}
		}

		// Header
		fmt.Printf("%-*s  %-*s  %s\n",
			nameW, "NAME",
			hostW, "HOST",
			"KEY",
		)
		fmt.Println(strings.Repeat("─", nameW+hostW+40))

		for _, a := range accounts {
			target := a.Host
			if a.Username != "" {
				target = a.Username + "@" + a.Host
			}

			keyInfo := "—"
			if a.KeyPath != "" {
				if sshutil.KeyExists(a.KeyPath) {
					keyInfo = "✓ " + a.KeyPath
				} else {
					keyInfo = "✗ " + a.KeyPath + " (missing)"
				}
			}

			fmt.Printf("%-*s  %-*s  %s\n",
				nameW, a.Name,
				hostW, target,
				keyInfo,
			)

			if verbose {
				if a.Description != "" {
					fmt.Printf("  %s\n", a.Description)
				}
				if a.Port != 0 && a.Port != 22 {
					fmt.Printf("  Port: %d\n", a.Port)
				}
				if a.JumpHost != "" {
					fmt.Printf("  Jump: %s\n", a.JumpHost)
				}
				if len(a.Tags) > 0 {
					fmt.Printf("  Tags: %s\n", strings.Join(a.Tags, ", "))
				}
				fmt.Printf("  cmd:  %s\n\n", sshutil.SSHCommand(a))
			}
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
	listCmd.Flags().BoolP("verbose", "v", false, "Show full details")
	listCmd.Flags().StringP("tag", "t", "", "Filter by tag")
}
