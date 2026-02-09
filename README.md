# gommet-ls

A fast Emmet language server written in Go for Neovim and other LSP clients.

## Features

- HTML abbreviation expansion (e.g., `div.container>ul>li*3`)
- CSS property shortcuts (e.g., `m10`, `df`, `tac`)
- Built-in snippets for common patterns
- Fast native Go implementation

## Installation

```bash
go build -o gommet-ls
```

## Neovim Setup

Add to your Neovim config:

```lua
vim.api.nvim_create_autocmd("FileType", {
  pattern = { "html", "css", "scss", "javascript", "typescript", "javascriptreact", "typescriptreact" },
  callback = function()
    vim.lsp.start({
      name = "gommet-ls",
      cmd = { "/path/to/gommet-ls" },
    })
  end,
})
```

## Usage

The language server provides completions automatically when typing Emmet abbreviations.

### HTML Examples

- `div.container` → `<div class="container"></div>`
- `ul>li*3` → nested list with 3 items
- `a:link` → `<a href="http://"></a>`
- `!` → HTML5 boilerplate

### CSS Examples

- `m10` → `margin: 10;`
- `df` → `display: flex;`
- `tac` → `text-align: center;`
- `posa` → `position: absolute;`
