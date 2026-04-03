package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/Orange-hanter/dotfiles/tools/sshm/internal/config"
	sshutil "github.com/Orange-hanter/dotfiles/tools/sshm/internal/ssh"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add <name>",
	Short: "Add or create an SSH account",
	Long: `Add a new SSH account profile.

If no --key is specified, a new Ed25519 key is generated automatically.

Examples:
  sshm add github --user git --host github.com
  sshm add myserver --user ubuntu --host 1.2.3.4 --port 2222
  sshm add work --user admin --host bastion.example.com --key ~/.ssh/work_id
  sshm add prod --user ec2-user --host prod.example.com --jump bastion.example.com`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		cfg, err := config.Load()
		if err != nil {
			return err
		}

		host, _    := cmd.Flags().GetString("host")
		user, _    := cmd.Flags().GetString("user")
		port, _    := cmd.Flags().GetInt("port")
		keyPath, _ := cmd.Flags().GetString("key")
		desc, _    := cmd.Flags().GetString("desc")
		keyType, _ := cmd.Flags().GetString("type")
		jump, _    := cmd.Flags().GetString("jump")
		tags, _    := cmd.Flags().GetStringSlice("tags")
		noGen, _   := cmd.Flags().GetBool("no-generate")

		if host == "" {
			return fmt.Errorf("--host is required")
		}

		// Determine key path
		if keyPath == "" {
			keyPath = config.DefaultKeyPath(name)
		}

		// Generate key if it doesn't exist and --no-generate is not set
		if !noGen && !sshutil.KeyExists(keyPath) {
			kt := sshutil.KeyTypeEd25519
			switch keyType {
			case "rsa", "rsa4096":
				kt = sshutil.KeyTypeRSA4096
			case "ecdsa":
				kt = sshutil.KeyTypeECDSA
			}

			comment := name
			if user != "" {
				comment = user + "@" + host
			}

			fmt.Printf("Generating %s key pair at %s...\n", kt, keyPath)
			absPath := keyPath
			if !filepath.IsAbs(keyPath) {
				home, _ := os.UserHomeDir()
				absPath = filepath.Join(home, keyPath[2:]) // handle ~/...
			}
			if err := sshutil.GenerateKey(absPath, kt, comment); err != nil {
				return fmt.Errorf("generating key: %w", err)
			}

			// Show public key
			pub, _ := sshutil.ReadPublicKey(absPath)
			fmt.Printf("\nPublic key:\n%s\n\n", pub)
		} else if !sshutil.KeyExists(keyPath) {
			fmt.Printf("Key %s not found. Account will be saved without a key.\n", keyPath)
			keyPath = ""
		}

		a := &config.Account{
			Name:        name,
			Username:    user,
			Host:        host,
			Port:        port,
			KeyPath:     keyPath,
			Description: desc,
			Tags:        tags,
			JumpHost:    jump,
		}

		if err := cfg.Add(a); err != nil {
			return err
		}
		if err := cfg.Save(); err != nil {
			return err
		}

		fmt.Printf("Account %q added.\n", name)
		fmt.Printf("  Host: %s@%s\n", user, host)
		fmt.Printf("  Key:  %s\n", keyPath)
		fmt.Printf("\nConnect with:  sshm connect %s\n", name)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().StringP("host",  "H", "", "Remote hostname or IP (required)")
	addCmd.Flags().StringP("user",  "u", "", "SSH username")
	addCmd.Flags().IntP("port",     "p", 22, "SSH port")
	addCmd.Flags().StringP("key",   "k", "", "Path to existing private key (generates new if omitted)")
	addCmd.Flags().StringP("desc",  "d", "", "Description")
	addCmd.Flags().StringP("type",  "t", "ed25519", "Key type: ed25519, rsa4096, ecdsa")
	addCmd.Flags().String("jump",        "", "Jump host (bastion)")
	addCmd.Flags().StringSlice("tags",   nil, "Tags (comma-separated)")
	addCmd.Flags().Bool("no-generate",   false, "Do not generate a new key if missing")
}
