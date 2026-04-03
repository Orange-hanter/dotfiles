package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Orange-hanter/dotfiles/tools/sshm/internal/config"
	sshutil "github.com/Orange-hanter/dotfiles/tools/sshm/internal/ssh"
	"github.com/atotto/clipboard"
	"github.com/spf13/cobra"
)

var keyCmd = &cobra.Command{
	Use:   "key <name>",
	Short: "Show or copy the public key for an account",
	Long: `Display the public SSH key for a given account.

Examples:
  sshm key github              # print public key
  sshm key github --copy       # copy to clipboard
  sshm key github --github     # print GitHub-friendly curl command`,
	Args: cobra.ExactArgs(1),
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

		pubKey, err := sshutil.ReadPublicKey(a.KeyPath)
		if err != nil {
			return err
		}

		copyFlag, _   := cmd.Flags().GetBool("copy")
		githubFlag, _ := cmd.Flags().GetBool("github")
		rawFlag, _    := cmd.Flags().GetBool("raw")

		if copyFlag {
			if err := clipboard.WriteAll(pubKey); err != nil {
				fmt.Fprintln(os.Stderr, "Clipboard unavailable — printing key instead:")
			} else {
				fmt.Println("Public key copied to clipboard.")
				return nil
			}
		}

		if githubFlag {
			fmt.Printf("# Add to GitHub:\n")
			fmt.Printf("# https://github.com/settings/ssh/new\n\n")
			fmt.Println(pubKey)
			fmt.Printf("\n# Or use GitHub CLI:\n")
			fmt.Printf("gh ssh-key add %s --title \"%s\"\n", pubKeyPath(a), a.Name)
			return nil
		}

		if rawFlag {
			fmt.Println(pubKey)
			return nil
		}

		// Default: pretty print
		fp, _ := sshutil.Fingerprint(a.KeyPath)
		fmt.Printf("Account:     %s\n", a.Name)
		fmt.Printf("Host:        %s@%s\n", a.Username, a.Host)
		fmt.Printf("Key file:    %s\n", a.KeyPath)
		if fp != "" {
			fmt.Printf("Fingerprint: %s\n", fp)
		}
		fmt.Printf("\nPublic key:\n%s\n", pubKey)
		fmt.Printf("\nTip: sshm key %s --copy   to copy to clipboard\n", a.Name)
		return nil
	},
}

var generateCmd = &cobra.Command{
	Use:   "generate <name>",
	Short: "Generate a new SSH key for an account",
	Long: `Generate a new Ed25519 (default), RSA-4096, or ECDSA key pair.

The key path is derived from the account's configured key_path,
or defaults to ~/.ssh/<name>_ed25519.

Examples:
  sshm generate github
  sshm generate work --type rsa4096`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}

		a := cfg.Find(args[0])
		if a == nil {
			return fmt.Errorf("account %q not found", args[0])
		}

		keyType, _ := cmd.Flags().GetString("type")
		force, _   := cmd.Flags().GetBool("force")

		keyPath := a.KeyPath
		if keyPath == "" {
			keyPath = config.DefaultKeyPath(a.Name)
			a.KeyPath = keyPath
			_ = cfg.Update(a.Name, a)
			_ = cfg.Save()
		}

		absPath := expandPath(keyPath)

		if sshutil.KeyExists(absPath) && !force {
			return fmt.Errorf("key already exists at %s (use --force to overwrite)", keyPath)
		}

		kt := sshutil.KeyTypeEd25519
		switch strings.ToLower(keyType) {
		case "rsa", "rsa4096":
			kt = sshutil.KeyTypeRSA4096
		case "ecdsa":
			kt = sshutil.KeyTypeECDSA
		}

		comment := a.Name
		if a.Username != "" {
			comment = a.Username + "@" + a.Host
		}

		fmt.Printf("Generating %s key at %s...\n", kt, keyPath)
		if err := sshutil.GenerateKey(absPath, kt, comment); err != nil {
			return err
		}

		pub, err := sshutil.ReadPublicKey(absPath)
		if err != nil {
			return err
		}

		fp, _ := sshutil.Fingerprint(absPath)
		fmt.Printf("\nKey generated successfully!\n")
		fmt.Printf("Private: %s\n", keyPath)
		fmt.Printf("Public:  %s.pub\n", keyPath)
		if fp != "" {
			fmt.Printf("Fingerprint: %s\n\n", fp)
		}
		fmt.Printf("Public key:\n%s\n", pub)
		fmt.Printf("\nAdd to server:  ssh-copy-id -i %s.pub %s@%s\n", absPath, a.Username, a.Host)
		return nil
	},
}

func pubKeyPath(a *config.Account) string {
	return expandPath(a.KeyPath) + ".pub"
}

func expandPath(p string) string {
	if strings.HasPrefix(p, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, p[2:])
	}
	return p
}

func init() {
	rootCmd.AddCommand(keyCmd)
	keyCmd.Flags().BoolP("copy",   "c", false, "Copy public key to clipboard")
	keyCmd.Flags().BoolP("github", "g", false, "Show GitHub-friendly output")
	keyCmd.Flags().BoolP("raw",    "r", false, "Print public key only (no decoration)")

	rootCmd.AddCommand(generateCmd)
	generateCmd.Flags().StringP("type",  "t", "ed25519", "Key type: ed25519, rsa4096, ecdsa")
	generateCmd.Flags().BoolP("force",   "f", false, "Overwrite existing key")
}
