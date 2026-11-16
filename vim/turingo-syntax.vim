" Vim/Neovim syntax file
" Highlights according to turingo syntax.
" For neovim, place in ~/.config/nvim/syntax/turingo.vim.
" For vim, place in ~/.vim/syntax/turingo.vim.
" Syntax: turingo
"

if exists("b:current_syntax")
  finish
endif

" States:
syntax match turingoState /^\s*\zs\k\+\ze\s\+\k\+:/
syntax match turingoState /->\s*\zs\k\+\ze\s\+\k\+:/

" Parameter names:
syntax match turingoParameter /\<\k\+\ze:/

" String values:
" The value ends at whitespace, or immediately before a :L/:R/:N suffix.
syntax match turingoString /:\zs[^ \t:]\+\ze\%(:[LRN]\>\|\s\|$\)/

" Special suffixes:
"   :N
"   :L
"   :R
"
" Only N, L, and R are highlighted; the preceding colon remains unhighlighted.
syntax match turingoSpecial /:\zs[LRN]\ze\%(\s\|$\)/

" Transition operator
syntax match turingoOperator /->/

" Lines beginning with #, optionally preceded by whitespace
syntax match turingoComment /\/\/.*$/
" Block comments
syntax region turingoBlockComment
      \ start=/\/\*/
      \ end=/\*\//
      \ keepend
      \ contains=turingoTodo

" TODO and FIXME highlighting inside comments
syntax keyword turingoTodo TODO FIXME contained

" Include directive:
"   include file.tm
syntax match turingoIncludeKeyword /^\s*\zsinclude\ze\s\+\S\+\s*$/
syntax match turingoIncludeFile /^\s*include\s\+\zs\S\+\ze\s*$/

" Highlight groups
highlight default link turingoState      Type
highlight default link turingoParameter  Identifier
highlight default link turingoString     String
highlight default link turingoSpecial    Special
highlight default link turingoOperator   Operator
highlight default link turingoComment    Comment
highlight default link turingoBlockComment    Comment
highlight default link turingoIncludeKeyword Include
highlight default link turingoIncludeFile    String
highlight default link turingoTodo Todo


let b:current_syntax = "turingo"
