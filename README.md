# gommet-ls

A fast Emmet language server written in Go for Neovim and other LSP clients.

## Features

- HTML abbreviation expansion (e.g., `div.container>ul>li*3`)
- Tailwind-style CSS utilities (e.g., `m-4`, `flex`, `text-center`)
- Built-in snippets for common patterns
- Fast native Go implementation

## Performance

Benchmarked with 10,000 iterations each:

### gommet-ls (Go)

| Abbreviation                               | Time/op  | Memory/op | Allocs/op |
| ------------------------------------------ | -------- | --------- | --------- |
| `div.container>ul>li*3`                    | 3,841 ns | 1,689 B   | 48        |
| `div#header+div.content+div#footer`        | 1,662 ns | 1,209 B   | 37        |
| `ul>li.item$*5`                            | 3,071 ns | 1,689 B   | 58        |
| `table>tr*3>td*4`                          | 3,190 ns | 1,536 B   | 44        |
| `div.wrapper>header+main>section*3+footer` | 4,167 ns | 2,161 B   | 58        |
| `!` (HTML5 boilerplate)                    | 28 ns    | 0 B       | 0         |
| `a:link`                                   | 27 ns    | 0 B       | 0         |
| `form:post>input:text+input:submit`        | 1,998 ns | 896 B     | 26        |

### VSCode Emmet Helper (Node.js)

| Abbreviation                        | Time/op   |
| ----------------------------------- | --------- |
| `div.container>ul>li*3`             | 87,271 ns |
| `div#header+div.content+div#footer` | 84,437 ns |
| `ul>li.item$*5`                     | 86,569 ns |
| `table>tr*3>td*4`                   | 90,360 ns |

**gommet-ls is ~22-54x faster** than VSCode's emmet-helper. Most expansions complete in **1-4 microseconds** with snippets cached at **~27 nanoseconds**.

Run benchmarks yourself:

```bash
go test ./gommet -bench=. -benchmem -benchtime=10000x
```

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
