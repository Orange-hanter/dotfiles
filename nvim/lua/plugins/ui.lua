return {
  -- Colorscheme
  {
    "catppuccin/nvim",
    name     = "catppuccin",
    priority = 1000,
    opts = {
      flavour          = "mocha",
      transparent_background = false,
      integrations = {
        cmp        = true,
        gitsigns   = true,
        telescope  = true,
        treesitter = true,
        which_key  = true,
        mason      = true,
        mini       = true,
      },
    },
    config = function(_, opts)
      require("catppuccin").setup(opts)
      vim.cmd.colorscheme("catppuccin")
    end,
  },

  -- Status line
  {
    "nvim-lualine/lualine.nvim",
    dependencies = { "nvim-tree/nvim-web-devicons" },
    opts = {
      options = {
        theme                = "catppuccin",
        globalstatus         = true,
        disabled_filetypes   = { statusline = { "dashboard" } },
        component_separators = { left = "", right = "" },
        section_separators   = { left = "", right = "" },
      },
    },
  },

  -- Buffer line
  {
    "akinsho/bufferline.nvim",
    dependencies = "nvim-tree/nvim-web-devicons",
    opts = {
      options = {
        diagnostics              = "nvim_lsp",
        always_show_bufferline   = false,
        offsets = {{
          filetype   = "neo-tree",
          text       = "File Explorer",
          highlight  = "Directory",
          text_align = "left",
        }},
      },
    },
  },

  -- Indent guides
  {
    "lukas-reineke/indent-blankline.nvim",
    main = "ibl",
    opts = {
      indent = { char = "│" },
      scope  = { enabled = false },
    },
  },

  -- Dashboard
  {
    "nvimdev/dashboard-nvim",
    event        = "VimEnter",
    dependencies = { "nvim-tree/nvim-web-devicons" },
    opts = {
      theme = "doom",
      config = {
        header = {
          "",
          "  ███╗   ██╗███████╗ ██████╗ ██╗   ██╗██╗███╗   ███╗",
          "  ████╗  ██║██╔════╝██╔═══██╗██║   ██║██║████╗ ████║",
          "  ██╔██╗ ██║█████╗  ██║   ██║██║   ██║██║██╔████╔██║",
          "  ██║╚██╗██║██╔══╝  ██║   ██║╚██╗ ██╔╝██║██║╚██╔╝██║",
          "  ██║ ╚████║███████╗╚██████╔╝ ╚████╔╝ ██║██║ ╚═╝ ██║",
          "  ╚═╝  ╚═══╝╚══════╝ ╚═════╝   ╚═══╝  ╚═╝╚═╝     ╚═╝",
          "",
        },
        center = {
          { icon = "  ", key = "f", desc = "Find File",    action = "Telescope find_files" },
          { icon = "  ", key = "r", desc = "Recent Files", action = "Telescope oldfiles" },
          { icon = "  ", key = "g", desc = "Live Grep",    action = "Telescope live_grep" },
          { icon = "  ", key = "s", desc = "Restore Session", action = "lua require('persistence').load()" },
          { icon = "  ", key = "l", desc = "Lazy",         action = "Lazy" },
          { icon = "  ", key = "q", desc = "Quit",         action = "qa" },
        },
        footer = function()
          local stats = require("lazy").stats()
          return { "⚡ " .. stats.count .. " plugins loaded in " .. stats.startuptime .. "ms" }
        end,
      },
    },
  },

  -- Which-key
  {
    "folke/which-key.nvim",
    event = "VeryLazy",
    opts = {
      spec = {
        { "<leader>f", group = "Find" },
        { "<leader>g", group = "Git" },
        { "<leader>l", group = "LSP" },
        { "<leader>b", group = "Buffer" },
        { "<leader>s", group = "Session" },
      },
    },
  },

  -- Notifications
  {
    "folke/noice.nvim",
    event        = "VeryLazy",
    dependencies = { "MunifTanjim/nui.nvim", "rcarriga/nvim-notify" },
    opts = {
      lsp = {
        override = {
          ["vim.lsp.util.convert_input_to_markdown_lines"] = true,
          ["vim.lsp.util.stylize_markdown"]                = true,
          ["cmp.entry.get_documentation"]                  = true,
        },
      },
      presets = {
        bottom_search         = true,
        command_palette       = true,
        long_message_to_split = true,
        inc_rename            = false,
      },
    },
  },
}
