package ssh

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Orange-hanter/dotfiles/tools/sshm/internal/config"
	"golang.org/x/crypto/ssh"
)

// KeyType represents the SSH key algorithm.
type KeyType string

const (
	KeyTypeEd25519 KeyType = "ed25519"
	KeyTypeRSA4096 KeyType = "rsa4096"
	KeyTypeECDSA   KeyType = "ecdsa"
)

// GenerateKey creates a new SSH key pair at the given path.
// Comment is embedded in the public key (e.g. "user@host").
func GenerateKey(keyPath string, keyType KeyType, comment string) error {
	if err := os.MkdirAll(filepath.Dir(keyPath), 0700); err != nil {
		return fmt.Errorf("creating ssh dir: %w", err)
	}

	var (
		privPEM []byte
		pubKey  ssh.PublicKey
		err     error
	)

	switch keyType {
	case KeyTypeEd25519:
		privPEM, pubKey, err = generateEd25519()
	case KeyTypeRSA4096:
		privPEM, pubKey, err = generateRSA(4096)
	case KeyTypeECDSA:
		privPEM, pubKey, err = generateECDSA()
	default:
		return fmt.Errorf("unknown key type: %s", keyType)
	}
	if err != nil {
		return err
	}

	// Write private key (mode 600)
	if err := os.WriteFile(keyPath, privPEM, 0600); err != nil {
		return fmt.Errorf("writing private key: %w", err)
	}

	// Write public key
	pubLine := strings.TrimSuffix(string(ssh.MarshalAuthorizedKey(pubKey)), "\n")
	if comment != "" {
		pubLine += " " + comment
	}
	pubPath := keyPath + ".pub"
	if err := os.WriteFile(pubPath, []byte(pubLine+"\n"), 0644); err != nil {
		return fmt.Errorf("writing public key: %w", err)
	}

	return nil
}

func generateEd25519() ([]byte, ssh.PublicKey, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, err
	}

	privDER, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return nil, nil, err
	}

	privPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privDER,
	})

	sshPub, err := ssh.NewPublicKey(pub)
	return privPEM, sshPub, err
}

func generateRSA(bits int) ([]byte, ssh.PublicKey, error) {
	priv, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, nil, err
	}

	privPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(priv),
	})

	sshPub, err := ssh.NewPublicKey(&priv.PublicKey)
	return privPEM, sshPub, err
}

func generateECDSA() ([]byte, ssh.PublicKey, error) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}

	privDER, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		return nil, nil, err
	}

	privPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "EC PRIVATE KEY",
		Bytes: privDER,
	})

	sshPub, err := ssh.NewPublicKey(&priv.PublicKey)
	return privPEM, sshPub, err
}

// ReadPublicKey reads the public key file for the given key path.
func ReadPublicKey(keyPath string) (string, error) {
	pubPath := expandHome(keyPath) + ".pub"
	data, err := os.ReadFile(pubPath)
	if err != nil {
		return "", fmt.Errorf("reading public key %s: %w", pubPath, err)
	}
	return strings.TrimSpace(string(data)), nil
}

// AddToAgent adds the key to the running ssh-agent.
func AddToAgent(keyPath string) error {
	cmd := exec.Command("ssh-add", expandHome(keyPath))
	cmd.Stdin  = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// RemoveFromAgent removes the key from ssh-agent.
func RemoveFromAgent(keyPath string) error {
	return exec.Command("ssh-add", "-d", expandHome(keyPath)).Run()
}

// AgentKeys returns a list of keys currently loaded in the agent.
func AgentKeys() ([]string, error) {
	out, err := exec.Command("ssh-add", "-l").CombinedOutput()
	if err != nil {
		if strings.Contains(string(out), "no identities") ||
			strings.Contains(string(out), "The agent has no identities") {
			return nil, nil
		}
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	return lines, nil
}

// Connect opens an SSH connection to the given account.
func Connect(a *config.Account) error {
	args := buildSSHArgs(a)
	cmd := exec.Command("ssh", args...)
	cmd.Stdin  = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// SSHCommand returns the ssh command string for an account (for display).
func SSHCommand(a *config.Account) string {
	args := buildSSHArgs(a)
	return "ssh " + strings.Join(args, " ")
}

func buildSSHArgs(a *config.Account) []string {
	var args []string
	if a.Port != 22 && a.Port != 0 {
		args = append(args, "-p", fmt.Sprintf("%d", a.Port))
	}
	if a.KeyPath != "" {
		args = append(args, "-i", expandHome(a.KeyPath))
	}
	if a.JumpHost != "" {
		args = append(args, "-J", a.JumpHost)
	}

	target := a.Host
	if a.Username != "" {
		target = a.Username + "@" + a.Host
	}
	args = append(args, target)
	return args
}

func expandHome(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[2:])
	}
	return path
}

// KeyExists checks if a key pair already exists at the given path.
func KeyExists(keyPath string) bool {
	_, err := os.Stat(expandHome(keyPath))
	return err == nil
}

// Fingerprint returns the fingerprint of a public key.
func Fingerprint(keyPath string) (string, error) {
	out, err := exec.Command("ssh-keygen", "-lf", expandHome(keyPath)+".pub").Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}
