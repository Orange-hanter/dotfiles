# XDG Base Directory
export XDG_CONFIG_HOME="$HOME/.config"
export XDG_DATA_HOME="$HOME/.local/share"
export XDG_CACHE_HOME="$HOME/.cache"
export XDG_STATE_HOME="$HOME/.local/state"

# PATH additions (evaluated early so they're available everywhere)
export PATH="$HOME/.local/bin:$PATH"
export PATH="$HOME/go/bin:$PATH"
export PATH="/opt/homebrew/bin:$PATH"        # Apple Silicon
export PATH="/usr/local/bin:$PATH"

# Go
export GOPATH="$HOME/go"

# Editor
export EDITOR="nvim"
export VISUAL="nvim"
