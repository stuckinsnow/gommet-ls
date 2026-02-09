-- Add to your init.lua

-- 1. Configure the LSP
vim.lsp.config.gommet_ls = {
  cmd = { "/mnt/Dev/development/personal/gommet-ls/gommet-ls" },
  filetypes = { "html", "css", "scss", "javascript", "typescript", "javascriptreact", "typescriptreact" },
  root_markers = { ".git" },
}

-- 2. Auto-enable for filetypes
vim.api.nvim_create_autocmd("FileType", {
  pattern = { "html", "css", "scss", "javascript", "typescript", "javascriptreact", "typescriptreact" },
  callback = function()
    vim.lsp.enable('gommet_ls')
  end,
})
