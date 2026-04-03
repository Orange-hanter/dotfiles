local map = vim.keymap.set

vim.g.mapleader      = " "
vim.g.maplocalleader = "\\"

-- Better defaults
map("n", "<Esc>",    "<cmd>nohlsearch<cr>")
map("n", "Q",        "<nop>")
map("i", "jk",       "<Esc>")
map("i", "kj",       "<Esc>")

-- Save / Quit
map({ "n", "i", "v" }, "<C-s>", "<cmd>w<cr><Esc>")
map("n", "<leader>q", "<cmd>q<cr>")
map("n", "<leader>Q", "<cmd>qa!<cr>")

-- Window navigation
map("n", "<C-h>", "<C-w>h")
map("n", "<C-j>", "<C-w>j")
map("n", "<C-k>", "<C-w>k")
map("n", "<C-l>", "<C-w>l")

-- Window resize
map("n", "<C-Up>",    "<cmd>resize +2<cr>")
map("n", "<C-Down>",  "<cmd>resize -2<cr>")
map("n", "<C-Left>",  "<cmd>vertical resize -2<cr>")
map("n", "<C-Right>", "<cmd>vertical resize +2<cr>")

-- Buffer navigation
map("n", "<S-l>", "<cmd>bnext<cr>")
map("n", "<S-h>", "<cmd>bprevious<cr>")
map("n", "<leader>bd", "<cmd>bdelete<cr>")
map("n", "<leader>bo", "<cmd>%bd|e#<cr>", { desc = "Close other buffers" })

-- Move lines
map("v", "J", ":m '>+1<cr>gv=gv")
map("v", "K", ":m '<-2<cr>gv=gv")

-- Better indenting
map("v", "<", "<gv")
map("v", ">", ">gv")

-- Center on scroll / search
map("n", "<C-d>", "<C-d>zz")
map("n", "<C-u>", "<C-u>zz")
map("n", "n",     "nzzzv")
map("n", "N",     "Nzzzv")

-- Paste without yanking selected
map("v", "p", '"_dP')

-- Diagnostics
map("n", "[d",        vim.diagnostic.goto_prev)
map("n", "]d",        vim.diagnostic.goto_next)
map("n", "<leader>e", vim.diagnostic.open_float)

-- File explorer
map("n", "<leader>fe", "<cmd>Oil<cr>", { desc = "File explorer" })

-- Lazy
map("n", "<leader>L", "<cmd>Lazy<cr>", { desc = "Lazy plugin manager" })
