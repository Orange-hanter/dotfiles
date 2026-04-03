#!/usr/bin/env bash
set -euo pipefail

DOTFILES_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
OS="$(uname -s)"
ARCH="$(uname -m)"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

info()    { echo -e "${BLUE}[INFO]${NC} $*"; }
success() { echo -e "${GREEN}[OK]${NC} $*"; }
warn()    { echo -e "${YELLOW}[WARN]${NC} $*"; }
error()   { echo -e "${RED}[ERROR]${NC} $*"; exit 1; }

# ─── Package manager ──────────────────────────────────────────────────────────

install_homebrew() {
  if ! command -v brew &>/dev/null; then
    info "Installing Homebrew..."
    /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
    # Add brew to PATH for Apple Silicon
    if [[ "$ARCH" == "arm64" ]]; then
      eval "$(/opt/homebrew/bin/brew shellenv)"
    fi
  else
    success "Homebrew already installed"
  fi
}

install_packages_macos() {
  install_homebrew

  local packages=(
    neovim tmux zsh git curl wget ripgrep fd fzf bat eza delta
    go jq yq gh tree htop lazygit
  )

  info "Installing packages via Homebrew..."
  brew install "${packages[@]}" 2>/dev/null || true

  # Casks
  brew install --cask font-jetbrains-mono-nerd-font 2>/dev/null || true
}

install_packages_linux() {
  if command -v apt-get &>/dev/null; then
    info "Detected apt (Debian/Ubuntu)"
    sudo apt-get update -qq
    sudo apt-get install -y \
      neovim tmux zsh git curl wget ripgrep fd-find fzf bat \
      golang-go jq gh tree htop build-essential
    # fd-find is named 'fdfind' on ubuntu
    [[ ! -f /usr/local/bin/fd ]] && sudo ln -sf "$(which fdfind)" /usr/local/bin/fd 2>/dev/null || true

  elif command -v pacman &>/dev/null; then
    info "Detected pacman (Arch)"
    sudo pacman -Sy --noconfirm \
      neovim tmux zsh git curl wget ripgrep fd fzf bat eza git-delta \
      go jq github-cli tree htop lazygit

  elif command -v dnf &>/dev/null; then
    info "Detected dnf (Fedora/RHEL)"
    sudo dnf install -y \
      neovim tmux zsh git curl wget ripgrep fd-find fzf bat \
      golang jq gh tree htop
  else
    warn "Unknown package manager. Install packages manually."
  fi
}

# ─── Symlinks ─────────────────────────────────────────────────────────────────

link() {
  local src="$1"
  local dst="$2"
  local dst_dir
  dst_dir="$(dirname "$dst")"

  mkdir -p "$dst_dir"

  if [[ -e "$dst" && ! -L "$dst" ]]; then
    warn "Backing up $dst → $dst.bak"
    mv "$dst" "$dst.bak"
  fi

  if [[ -L "$dst" ]]; then
    rm "$dst"
  fi

  ln -sf "$src" "$dst"
  success "Linked $src → $dst"
}

setup_symlinks() {
  info "Creating symlinks..."

  # Neovim
  link "$DOTFILES_DIR/nvim" "$HOME/.config/nvim"

  # Zsh
  link "$DOTFILES_DIR/zsh/.zshrc" "$HOME/.zshrc"
  link "$DOTFILES_DIR/zsh/.zshenv" "$HOME/.zshenv"
  [[ -f "$DOTFILES_DIR/zsh/.zprofile" ]] && \
    link "$DOTFILES_DIR/zsh/.zprofile" "$HOME/.zprofile"

  # Git
  link "$DOTFILES_DIR/git/.gitconfig" "$HOME/.gitconfig"
  link "$DOTFILES_DIR/git/.gitignore_global" "$HOME/.gitignore_global"

  # Tmux
  link "$DOTFILES_DIR/tmux/.tmux.conf" "$HOME/.tmux.conf"

  # Scripts → user bin
  mkdir -p "$HOME/.local/bin"
  for script in "$DOTFILES_DIR"/scripts/*; do
    [[ -x "$script" ]] && link "$script" "$HOME/.local/bin/$(basename "$script")"
  done
}

# ─── Neovim plugins ───────────────────────────────────────────────────────────

setup_neovim() {
  info "Setting up Neovim (lazy.nvim will bootstrap on first launch)..."
  # lazy.nvim self-bootstraps from init.lua — nothing to do here
  success "Neovim ready (run 'nvim' to install plugins)"
}

# ─── Zsh ──────────────────────────────────────────────────────────────────────

setup_zsh() {
  # Set zsh as default shell if it isn't already
  local zsh_path
  zsh_path="$(command -v zsh)"

  if [[ "$SHELL" != "$zsh_path" ]]; then
    info "Setting zsh as default shell..."
    if ! grep -q "$zsh_path" /etc/shells; then
      echo "$zsh_path" | sudo tee -a /etc/shells
    fi
    chsh -s "$zsh_path" || warn "Could not change shell. Run: chsh -s $zsh_path"
  else
    success "Zsh already default shell"
  fi

  # Install zsh-autosuggestions and zsh-syntax-highlighting
  local ZSH_CUSTOM="${ZSH_CUSTOM:-$HOME/.config/zsh/plugins}"
  mkdir -p "$ZSH_CUSTOM"

  if [[ ! -d "$ZSH_CUSTOM/zsh-autosuggestions" ]]; then
    git clone --depth=1 https://github.com/zsh-users/zsh-autosuggestions \
      "$ZSH_CUSTOM/zsh-autosuggestions"
  fi

  if [[ ! -d "$ZSH_CUSTOM/zsh-syntax-highlighting" ]]; then
    git clone --depth=1 https://github.com/zsh-users/zsh-syntax-highlighting \
      "$ZSH_CUSTOM/zsh-syntax-highlighting"
  fi

  # Starship prompt
  if ! command -v starship &>/dev/null; then
    info "Installing Starship prompt..."
    curl -sS https://starship.rs/install.sh | sh -s -- --yes
  fi
}

# ─── Tmux plugins ─────────────────────────────────────────────────────────────

setup_tmux() {
  local TPM_DIR="$HOME/.tmux/plugins/tpm"
  if [[ ! -d "$TPM_DIR" ]]; then
    info "Installing Tmux Plugin Manager..."
    git clone --depth=1 https://github.com/tmux-plugins/tpm "$TPM_DIR"
    success "TPM installed. Press prefix+I inside tmux to install plugins."
  else
    success "TPM already installed"
  fi
}

# ─── sshm tool ────────────────────────────────────────────────────────────────

build_sshm() {
  local SSHM_DIR="$DOTFILES_DIR/tools/sshm"
  local INSTALL_BIN="$HOME/.local/bin/sshm"

  if [[ ! -f "$SSHM_DIR/go.mod" ]]; then
    warn "sshm source not found, skipping build"
    return
  fi

  info "Building sshm..."
  (cd "$SSHM_DIR" && go build -ldflags="-s -w" -o "$INSTALL_BIN" .)
  chmod +x "$INSTALL_BIN"
  success "sshm installed → $INSTALL_BIN"
}

# ─── Main ─────────────────────────────────────────────────────────────────────

main() {
  echo ""
  echo "  ██████╗  ██████╗ ████████╗███████╗██╗██╗     ███████╗███████╗"
  echo "  ██╔══██╗██╔═══██╗╚══██╔══╝██╔════╝██║██║     ██╔════╝██╔════╝"
  echo "  ██║  ██║██║   ██║   ██║   █████╗  ██║██║     █████╗  ███████╗"
  echo "  ██║  ██║██║   ██║   ██║   ██╔══╝  ██║██║     ██╔══╝  ╚════██║"
  echo "  ██████╔╝╚██████╔╝   ██║   ██║     ██║███████╗███████╗███████║"
  echo "  ╚═════╝  ╚═════╝    ╚═╝   ╚═╝     ╚═╝╚══════╝╚══════╝╚══════╝"
  echo ""
  info "System: $OS / $ARCH"
  info "Dotfiles: $DOTFILES_DIR"
  echo ""

  case "$OS" in
    Darwin) install_packages_macos ;;
    Linux)  install_packages_linux ;;
    *)      error "Unsupported OS: $OS" ;;
  esac

  setup_symlinks
  setup_zsh
  setup_neovim
  setup_tmux
  build_sshm

  echo ""
  success "Done! Restart your shell or run: exec zsh"
}

main "$@"
