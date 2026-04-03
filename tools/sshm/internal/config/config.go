package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Account represents an SSH account/connection profile.
type Account struct {
	Name        string `toml:"name"`
	Username    string `toml:"username"`
	Host        string `toml:"host"`
	Port        int    `toml:"port"`
	KeyPath     string `toml:"key_path"`
	Description string `toml:"description"`
	Tags        []string `toml:"tags,omitempty"`
	// JumpHost allows proxying through a bastion
	JumpHost string `toml:"jump_host,omitempty"`
}

// Config is the top-level configuration file structure.
type Config struct {
	Accounts []*Account `toml:"accounts"`
}

// Dir returns the sshm config directory.
func Dir() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "sshm")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "sshm")
}

// Path returns the full path to the config file.
func Path() string {
	return filepath.Join(Dir(), "accounts.toml")
}

// Load reads the config from disk. Returns an empty config if file doesn't exist.
func Load() (*Config, error) {
	path := Path()
	cfg := &Config{}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return cfg, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	if _, err := toml.Decode(string(data), cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}
	return cfg, nil
}

// Save writes the config back to disk.
func (c *Config) Save() error {
	if err := os.MkdirAll(Dir(), 0700); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	f, err := os.OpenFile(Path(), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("opening config file: %w", err)
	}
	defer f.Close()

	return toml.NewEncoder(f).Encode(c)
}

// Find returns an account by name, or nil if not found.
func (c *Config) Find(name string) *Account {
	for _, a := range c.Accounts {
		if a.Name == name {
			return a
		}
	}
	return nil
}

// Add appends a new account. Returns error if name already exists.
func (c *Config) Add(a *Account) error {
	if c.Find(a.Name) != nil {
		return fmt.Errorf("account %q already exists", a.Name)
	}
	if a.Port == 0 {
		a.Port = 22
	}
	c.Accounts = append(c.Accounts, a)
	return nil
}

// Remove deletes an account by name. Returns error if not found.
func (c *Config) Remove(name string) error {
	for i, a := range c.Accounts {
		if a.Name == name {
			c.Accounts = append(c.Accounts[:i], c.Accounts[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("account %q not found", name)
}

// Update replaces an account with updated data.
func (c *Config) Update(name string, updated *Account) error {
	for i, a := range c.Accounts {
		if a.Name == name {
			updated.Name = name
			c.Accounts[i] = updated
			return nil
		}
	}
	return fmt.Errorf("account %q not found", name)
}

// DefaultKeyPath returns the conventional key path for an account.
func DefaultKeyPath(name string) string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".ssh", name+"_ed25519")
}
