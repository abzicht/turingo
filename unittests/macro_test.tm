define ipsum dolor

// Preprocessor magic: a "define" can hold another define.
define foo(a, b) \
    define state_a(c) a -> c \
    state_a(b) \
    undef state_a

foo(lorem, ipsum)
main -> lorem
dolor
