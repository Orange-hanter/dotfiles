.PHONY: install update sshm clean

DOTFILES_DIR := $(shell pwd)
BIN_DIR      := $(HOME)/.local/bin

install:
	@bash $(DOTFILES_DIR)/install.sh

update:
	@git pull --rebase
	@$(MAKE) sshm
	@echo "Dotfiles updated."

sshm:
	@echo "Building sshm..."
	@cd $(DOTFILES_DIR)/tools/sshm && \
		go build -ldflags="-s -w" -o $(BIN_DIR)/sshm .
	@echo "sshm installed → $(BIN_DIR)/sshm"

clean:
	@rm -f $(BIN_DIR)/sshm

link-nvim:
	@ln -sf $(DOTFILES_DIR)/nvim $(HOME)/.config/nvim

link-zsh:
	@ln -sf $(DOTFILES_DIR)/zsh/.zshrc  $(HOME)/.zshrc
	@ln -sf $(DOTFILES_DIR)/zsh/.zshenv $(HOME)/.zshenv

link-git:
	@ln -sf $(DOTFILES_DIR)/git/.gitconfig       $(HOME)/.gitconfig
	@ln -sf $(DOTFILES_DIR)/git/.gitignore_global $(HOME)/.gitignore_global

link-tmux:
	@ln -sf $(DOTFILES_DIR)/tmux/.tmux.conf $(HOME)/.tmux.conf

links: link-nvim link-zsh link-git link-tmux
