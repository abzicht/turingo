" Vim/Neovim file type description.
" Applies turingo syntax on all files ending with .tm.
" For neovim, place in ~/.config/nvim/ftdetect/turingo.tm.
" For vim, place in ~/.vim/ftdetect/turingo.tm.
augroup turingo_filetype
  autocmd!
  autocmd BufRead,BufNewFile *.tm set ft=turingo
  " Use "setfiletype turingo" instead of "set ft=turingo in order to prevent
  " overwriting previously applied filetype rules.
augroup END
