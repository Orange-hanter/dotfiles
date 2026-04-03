# ─── History ──────────────────────────────────────────────────────────────────
HISTFILE="$HOME/.zsh_history"
HISTSIZE=50000
SAVEHIST=50000
setopt HIST_IGNORE_ALL_DUPS
setopt HIST_SAVE_NO_DUPS
setopt HIST_REDUCE_BLANKS
setopt SHARE_HISTORY
setopt EXTENDED_HISTORY

# ─── Options ──────────────────────────────────────────────────────────────────
setopt AUTO_CD
setopt AUTO_PUSHD
setopt PUSHD_IGNORE_DUPS
setopt CORRECT
setopt COMPLETE_IN_WORD
setopt NO_BEEP

# ─── Completion ───────────────────────────────────────────────────────────────
autoload -Uz compinit
compinit -d "$XDG_CACHE_HOME/zsh/zcompdump-$ZSH_VERSION"

zstyle ':completion:*' menu select
zstyle ':completion:*' matcher-list 'm:{a-zA-Z}={A-Za-z}'
zstyle ':completion:*' list-colors "${(s.:.)LS_COLORS}"
zstyle ':completion:*:*:*:*:descriptions' format '%F{green}-- %d --%f'
zstyle ':completion:*:messages'    format ' %F{purple} -- %d --%f'
zstyle ':completion:*:warnings'    format ' %F{red}-- no matches found --%f'

# ─── Plugins ──────────────────────────────────────────────────────────────────
ZSH_PLUGIN_DIR="${XDG_CONFIG_HOME}/zsh/plugins"

_source_plugin() { [[ -f "$1" ]] && source "$1"; }

_source_plugin "$ZSH_PLUGIN_DIR/zsh-autosuggestions/zsh-autosuggestions.zsh"
_source_plugin "$ZSH_PLUGIN_DIR/zsh-syntax-highlighting/zsh-syntax-highlighting.zsh"

ZSH_AUTOSUGGEST_HIGHLIGHT_STYLE="fg=#6c7086"
ZSH_AUTOSUGGEST_STRATEGY=(history completion)

# ─── Key bindings ─────────────────────────────────────────────────────────────
bindkey -e   # Emacs mode
bindkey '^[[A' history-search-backward
bindkey '^[[B' history-search-forward
bindkey '^[[H' beginning-of-line
bindkey '^[[F' end-of-line
bindkey '^[[3~' delete-char

# ─── FZF ──────────────────────────────────────────────────────────────────────
if command -v fzf &>/dev/null; then
  export FZF_DEFAULT_COMMAND='fd --type f --hidden --follow --exclude .git'
  export FZF_CTRL_T_COMMAND="$FZF_DEFAULT_COMMAND"
  export FZF_DEFAULT_OPTS='
    --height 40% --layout=reverse --border
    --color=bg+:#313244,bg:#1e1e2e,spinner:#f5e0dc,hl:#f38ba8
    --color=fg:#cdd6f4,header:#f38ba8,info:#cba6f7,pointer:#f5e0dc
    --color=marker:#f5e0dc,fg+:#cdd6f4,prompt:#cba6f7,hl+:#f38ba8
  '
  # Shell integration
  eval "$(fzf --zsh)" 2>/dev/null || true
fi

# ─── Aliases ──────────────────────────────────────────────────────────────────
# Navigation
alias ..='cd ..'
alias ...='cd ../..'
alias ....='cd ../../..'
alias ~='cd ~'

# ls replacement (eza)
if command -v eza &>/dev/null; then
  alias ls='eza --icons'
  alias ll='eza --icons -la --git'
  alias lt='eza --icons --tree --level=2'
  alias lta='eza --icons --tree --level=2 -a'
else
  alias ls='ls --color=auto'
  alias ll='ls -lahF'
fi

# cat replacement (bat)
if command -v bat &>/dev/null; then
  alias cat='bat --paging=never'
  alias less='bat'
fi

# Neovim
alias v='nvim'
alias vi='nvim'
alias vim='nvim'

# Git
alias g='git'
alias gs='git status'
alias ga='git add'
alias gc='git commit'
alias gp='git push'
alias gl='git pull'
alias gd='git diff'
alias gb='git branch'
alias gco='git checkout'
alias glg='git log --oneline --graph --decorate'
alias lg='lazygit'

# Utilities
alias grep='grep --color=auto'
alias df='df -h'
alias du='du -sh'
alias mkdir='mkdir -p'
alias cp='cp -iv'
alias mv='mv -iv'
alias rm='rm -iv'
alias reload='exec zsh'
alias dotfiles='cd ~/Git/dotfiles'

# Docker
alias dk='docker'
alias dkc='docker compose'
alias dkps='docker ps'

# Kubernetes
alias k='kubectl'
alias kgp='kubectl get pods'
alias kgs='kubectl get services'

# ─── Functions ────────────────────────────────────────────────────────────────

# Create directory and cd into it
mkcd() { mkdir -p "$1" && cd "$1"; }

# Find and kill process by name
killnamed() { ps aux | grep "$1" | grep -v grep | awk '{print $2}' | xargs kill -9; }

# Extract archives
extract() {
  case "$1" in
    *.tar.bz2) tar xjf "$1"  ;;
    *.tar.gz)  tar xzf "$1"  ;;
    *.bz2)     bunzip2 "$1"  ;;
    *.rar)     unrar x "$1"  ;;
    *.gz)      gunzip "$1"   ;;
    *.tar)     tar xf "$1"   ;;
    *.zip)     unzip "$1"    ;;
    *.7z)      7z x "$1"     ;;
    *)         echo "Unknown archive: $1" ;;
  esac
}

# fzf cd
fcd() {
  local dir
  dir=$(fd --type d --hidden --follow --exclude .git 2>/dev/null | fzf) && cd "$dir"
}

# Quick HTTP server
serve() { python3 -m http.server "${1:-8000}"; }

# Show PATH entries
path() { echo "$PATH" | tr ':' '\n'; }

# ─── Prompt (Starship) ────────────────────────────────────────────────────────
if command -v starship &>/dev/null; then
  eval "$(starship init zsh)"
fi

# ─── Tool integrations ────────────────────────────────────────────────────────
# zoxide (smarter cd)
if command -v zoxide &>/dev/null; then
  eval "$(zoxide init zsh --cmd cd)"
fi

# direnv
if command -v direnv &>/dev/null; then
  eval "$(direnv hook zsh)"
fi

# SSH agent auto-start
if [[ -z "$SSH_AUTH_SOCK" ]]; then
  eval "$(ssh-agent -s)" >/dev/null
fi

# ─── Local overrides ──────────────────────────────────────────────────────────
[[ -f "$HOME/.zshrc.local" ]] && source "$HOME/.zshrc.local"
