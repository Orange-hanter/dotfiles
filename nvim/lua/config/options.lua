local opt = vim.opt

-- UI
opt.number         = true
opt.relativenumber = true
opt.signcolumn     = "yes"
opt.cursorline     = true
opt.termguicolors  = true
opt.scrolloff      = 8
opt.sidescrolloff  = 8
opt.showmode       = false
opt.laststatus     = 3
opt.cmdheight      = 1
opt.pumheight      = 10

-- Indentation
opt.expandtab   = true
opt.shiftwidth  = 2
opt.tabstop     = 2
opt.smartindent = true

-- Search
opt.ignorecase = true
opt.smartcase  = true
opt.hlsearch   = true
opt.incsearch  = true

-- Files
opt.swapfile = false
opt.backup   = false
opt.undofile = true
opt.undodir  = vim.fn.stdpath("data") .. "/undo"

-- Splits
opt.splitbelow = true
opt.splitright = true

-- Performance
opt.updatetime  = 200
opt.timeoutlen  = 300
opt.ttimeoutlen = 10

-- Clipboard
opt.clipboard = "unnamedplus"

-- Completion
opt.completeopt = "menu,menuone,noselect"

-- Wrapping
opt.wrap     = false
opt.linebreak = true

-- Mouse
opt.mouse = "a"
