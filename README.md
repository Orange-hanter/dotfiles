# dotfiles

Personal dotfiles for macOS and Linux, with a built-in SSH account manager (`sshm`).

## Quick install

```bash
git clone https://github.com/Orange-hanter/dotfiles ~/Git/dotfiles
cd ~/Git/dotfiles
bash install.sh
```

One command. Works on macOS (Homebrew) and Linux (apt / pacman / dnf).

What it does:
- Installs packages (nvim, tmux, zsh, fzf, ripgrep, go, gh, …)
- Creates symlinks for all configs
- Sets zsh as default shell + installs plugins
- Installs Starship prompt
- Builds and installs `sshm`

---

## Structure

```
dotfiles/
├── install.sh          ← entry point
├── Makefile
├── nvim/               ← Neovim config (lazy.nvim)
├── zsh/                ← .zshrc, .zshenv
├── git/                ← .gitconfig, .gitignore_global
├── tmux/               ← .tmux.conf
├── scripts/            ← system utility scripts
└── tools/
    └── sshm/           ← SSH manager (Go CLI + TUI)
```

---

## sshm — SSH Manager

A fast CLI + TUI tool for managing SSH accounts and keys.

### Install

```bash
make sshm
# or after install.sh it's already at ~/.local/bin/sshm
```

### Usage

```bash
# Open interactive TUI
sshm

# Add an account (auto-generates Ed25519 key)
sshm add github --host github.com --user git
sshm add myserver --host 1.2.3.4 --user ubuntu --port 22
sshm add prod --host prod.example.com --user ec2-user --jump bastion.example.com

# List accounts
sshm list
sshm list --verbose
sshm list --tag work

# Connect
sshm connect github
sshm connect myserver

# Work with keys
sshm key github            # show public key + fingerprint
sshm key github --copy     # copy public key to clipboard
sshm key github --raw      # raw key only (pipe-friendly)
sshm key github --github   # GitHub-friendly output

# Generate a new key for an existing account
sshm generate github
sshm generate work --type rsa4096

# ssh-agent
sshm agent list
sshm agent add github
sshm agent remove github

# Remove account
sshm remove myserver
```

### Account storage

Config lives at `~/.config/sshm/accounts.toml`:

```toml
[[accounts]]
name        = "github"
username    = "git"
host        = "github.com"
port        = 22
key_path    = "~/.ssh/github_ed25519"
description = "GitHub personal"
tags        = ["personal"]

[[accounts]]
name        = "prod"
username    = "ec2-user"
host        = "prod.example.com"
key_path    = "~/.ssh/prod_ed25519"
jump_host   = "bastion.example.com"
tags        = ["work", "aws"]
```

---

## Update

```bash
cd ~/Git/dotfiles
make update
# or
scripts/update-all
```
