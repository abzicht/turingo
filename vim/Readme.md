# Vim Markup

The `*.vim` files in this folder can be added to a `vim` / `neovim`
configuration in order to add syntax highlighting for `turingo` code.

With `turingo-ftdetect.vim`, the syntax of `turingo-syntax.vim` is automatically
applied on files with suffix `.tm`.

## Neovim

1. Copy `turingo-ftdetect.vim` to `~/.config/nvim/ftdetect/turingo.vim`
2. Copy `turingo-syntax.vim` to `~/.config/nvim/syntax/turingo.vim`

Note: filenames in target directory must be precisely `turingo.vim`.

## Vim

1. Copy `turingo-ftdetect.vim` to `~/.vim/ftdetect/turingo.vim`
2. Copy `turingo-syntax.vim` to `~/.vim/syntax/turingo.vim`

Note: filenames in target directory must be precisely `turingo.vim`.
