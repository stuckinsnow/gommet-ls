# gommet-ls

A fast Emmet language server written in Go for Neovim and other LSP clients.

## Features

- HTML abbreviation expansion (e.g., `div.container>ul>li*3`)
- Tailwind-style CSS utilities (e.g., `m-4`, `flex`, `text-center`)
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

- `flex` → `display: flex;`
- `mr-2` → `margin-right: 0.5rem;`
- `gap-4` → `gap: 1rem;`
- `text-center` → `text-align: center;`
- `bg-gray-100` → `background-color: #f3f4f6;`
- `p-4` → `padding: 1rem;`
- `rounded-lg` → `border-radius: 0.5rem;`
