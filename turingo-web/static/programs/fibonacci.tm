/*
 * This Turing machine calculates the Fibonacci sequence and writes it to the
 * "out" tape in big-endian.
 * The machine never terminates.
 */


/*
* How?
* The machine uses two tapes, "a" and "b", to store the two most recent values
* of the sequence. It computes their sum in a "cache" tape and writes it back
* to the "a" or "b", depending on which tape holds the less recent value of the
* sequence.
* During the writeback, it also appends the value from "cache" to the "out" tape.
*/

// Initialization
main         -> fibo a:0 b:1 writeback:a out:1
// Addition rules
fibo a:0 b:0 -> fibo cache:0:R a::R b::R
fibo a:# b:0 -> fibo cache:0:R      b::R
fibo a:0 b:# -> fibo cache:0:R a::R
fibo a:1 b:0 -> fibo cache:1:R a::R b::R
fibo a:1 b:# -> fibo cache:1:R a::R
fibo a:# b:1 -> fibo cache:1:R      b::R
fibo a:0 b:1 -> fibo cache:1:R a::R b::R

fibo a:1 b:1 -> carry cache:0:R a::R b::R
fibo a:# b:# -> finish cache::L a::L b::L out:#

// Addition rules with the "carry bit" set
carry a:0 b:0 -> fibo  cache:1:R a::R b::R
carry a:# b:0 -> fibo  cache:1:R      b::R
carry a:0 b:# -> fibo  cache:1:R a::R
carry a:1 b:0 -> carry cache:0:R a::R b::R
carry a:1 b:# -> carry cache:0:R a::R
carry a:# b:1 -> carry cache:0:R      b::R
carry a:0 b:1 -> carry cache:0:R a::R b::R

carry a:1 b:1 -> carry cache:1:R a::R b::R
carry a:# b:# -> finish cache:1 a::L b::L out:#

/* Upon finishing, write back sum from cache to tape a or tape b and log value
   to tape "out". */
define macro_writeback(tape_writeback, tape_moveback) \
    finish writeback:tape_writeback cache:0 -> finish tape_writeback:0:L cache:#:L out:0 \
    finish writeback:tape_writeback cache:1 -> finish tape_writeback:1:L cache:#:L out:1 \
    finish writeback:tape_writeback tape_moveback:1 -> finish tape_moveback::L \
    finish writeback:tape_writeback tape_moveback:0 -> finish tape_moveback::L \
    finish writeback:tape_writeback tape_moveback:# cache:# -> fibo writeback:tape_moveback cache::R tape_writeback::R tape_moveback::R

macro_writeback(a, b)
macro_writeback(b, a)

