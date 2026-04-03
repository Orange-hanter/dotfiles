return {
  -- Treesitter
  {
    "nvim-treesitter/nvim-treesitter",
    build = ":TSUpdate",
    event = "BufReadPost",
    opts  = {
      ensure_installed = {
        "bash", "c", "go", "gomod", "gowork", "gosum",
        "json", "jsonc", "lua", "markdown", "markdown_inline",
        "python", "regex", "rust", "toml", "tsx",
        "typescript", "javascript", "vim", "vimdoc", "yaml",
      },
      highlight  = { enable = true },
      indent     = { enable = true },
      incremental_selection = {
        enable  = true,
        keymaps = {
          init_selection    = "<C-space>",
          node_incremental  = "<C-space>",
          scope_incremental = false,
          node_decremental  = "<bs>",
        },
      },
    },
    config = function(_, opts)
      require("nvim-treesitter.configs").setup(opts)
    end,
  },

  -- Mason (LSP installer)
  {
    "williamboman/mason.nvim",
    build = ":MasonUpdate",
    opts  = { ui = { border = "rounded" } },
  },

  {
    "williamboman/mason-lspconfig.nvim",
    dependencies = { "williamboman/mason.nvim" },
    opts = {
      ensure_installed = {
        "lua_ls", "gopls", "pyright", "ts_ls",
        "rust_analyzer", "bashls", "jsonls", "yamlls",
      },
      automatic_installation = true,
    },
  },

  -- LSP config
  {
    "neovim/nvim-lspconfig",
    dependencies = {
      "williamboman/mason-lspconfig.nvim",
      "hrsh7th/cmp-nvim-lsp",
      { "folke/neodev.nvim", opts = {} },
    },
    config = function()
      local capabilities = require("cmp_nvim_lsp").default_capabilities()

      local on_attach = function(_, buffer)
        local map = function(keys, func, desc)
          vim.keymap.set("n", keys, func, { buffer = buffer, desc = "LSP: " .. desc })
        end
        map("gd",         vim.lsp.buf.definition,       "Go to definition")
        map("gD",         vim.lsp.buf.declaration,      "Go to declaration")
        map("gr",         vim.lsp.buf.references,       "References")
        map("gi",         vim.lsp.buf.implementation,   "Go to implementation")
        map("gt",         vim.lsp.buf.type_definition,  "Type definition")
        map("K",          vim.lsp.buf.hover,            "Hover docs")
        map("<C-k>",      vim.lsp.buf.signature_help,   "Signature help")
        map("<leader>lr", vim.lsp.buf.rename,           "Rename")
        map("<leader>la", vim.lsp.buf.code_action,      "Code action")
        map("<leader>lf", function() vim.lsp.buf.format({ async = true }) end, "Format")
      end

      local servers = {
        lua_ls = {
          settings = { Lua = {
            workspace = { checkThirdParty = false },
            telemetry = { enable = false },
          }},
        },
        gopls = {
          settings = { gopls = {
            gofumpt      = true,
            analyses     = { unusedparams = true },
            staticcheck  = true,
          }},
        },
        pyright  = {},
        ts_ls    = {},
        rust_analyzer = {},
        bashls   = {},
        jsonls   = {},
        yamlls   = {},
      }

      for server, config in pairs(servers) do
        config.capabilities = capabilities
        config.on_attach    = on_attach
        require("lspconfig")[server].setup(config)
      end
    end,
  },

  -- Completion
  {
    "hrsh7th/nvim-cmp",
    event = "InsertEnter",
    dependencies = {
      "hrsh7th/cmp-nvim-lsp",
      "hrsh7th/cmp-buffer",
      "hrsh7th/cmp-path",
      "L3MON4D3/LuaSnip",
      "saadparwaiz1/cmp_luasnip",
      "rafamadriz/friendly-snippets",
      "onsails/lspkind.nvim",
    },
    config = function()
      local cmp     = require("cmp")
      local luasnip = require("luasnip")
      local lspkind = require("lspkind")

      require("luasnip.loaders.from_vscode").lazy_load()

      cmp.setup({
        snippet = {
          expand = function(args) luasnip.lsp_expand(args.body) end,
        },
        mapping = cmp.mapping.preset.insert({
          ["<C-n>"]   = cmp.mapping.select_next_item(),
          ["<C-p>"]   = cmp.mapping.select_prev_item(),
          ["<C-b>"]   = cmp.mapping.scroll_docs(-4),
          ["<C-f>"]   = cmp.mapping.scroll_docs(4),
          ["<C-Space>"] = cmp.mapping.complete(),
          ["<C-e>"]   = cmp.mapping.abort(),
          ["<CR>"]    = cmp.mapping.confirm({ select = true }),
          ["<Tab>"]   = cmp.mapping(function(fallback)
            if cmp.visible() then
              cmp.select_next_item()
            elseif luasnip.expand_or_jumpable() then
              luasnip.expand_or_jump()
            else
              fallback()
            end
          end, { "i", "s" }),
          ["<S-Tab>"] = cmp.mapping(function(fallback)
            if cmp.visible() then
              cmp.select_prev_item()
            elseif luasnip.jumpable(-1) then
              luasnip.jump(-1)
            else
              fallback()
            end
          end, { "i", "s" }),
        }),
        sources = cmp.config.sources({
          { name = "nvim_lsp" },
          { name = "luasnip" },
          { name = "buffer" },
          { name = "path" },
        }),
        formatting = {
          format = lspkind.cmp_format({
            mode   = "symbol_text",
            maxwidth = 50,
          }),
        },
      })
    end,
  },

  -- Linting & formatting
  {
    "stevearc/conform.nvim",
    event = "BufWritePre",
    keys  = {
      { "<leader>lf", function() require("conform").format({ async = true }) end, desc = "Format file" },
    },
    opts = {
      formatters_by_ft = {
        lua        = { "stylua" },
        go         = { "gofumpt", "goimports" },
        python     = { "isort", "black" },
        javascript = { "prettier" },
        typescript = { "prettier" },
        json       = { "prettier" },
        yaml       = { "prettier" },
        markdown   = { "prettier" },
        sh         = { "shfmt" },
      },
      format_on_save = {
        timeout_ms = 500,
        lsp_fallback = true,
      },
    },
  },
}
