name=curing
builddir=build
dbgdir=build_dbg
target=$(builddir)/$(name)
target_dbg=$(dbgdir)/$(name)_dbg

c_files=./*.c

LIBS=-lm
LDFLAGS+=$(LIBS)

CC=gcc
INCLUDE=-I.
CFLAGS+=-std=gnu23 -Wall $(INCLUDE)
FLAGSBUILD=-O3 -ffast-math -foptimize-strlen
FLAGSDBG=-O0 -g -DDEBUG

all: $(target) $(target_dbg)


$(builddir) $(dbgdir):
	mkdir $@

# Remove debug information from the build
$(target): $(builddir) $(c_files)
	$(CC) $(FLAGSBUILD) $(CFLAGS) $(LDFLAGS) -o $@ $(c_files)

# Keep debug information in the build
$(target_dbg): $(dbgdir) $(c_files)
	$(CC) $(FLAGSDBG) $(CFLAGS) $(LDFLAGS) -o $@ $(c_files)

# Run a clean build
run: $(target)
	./$(target) $(TURING_PROGRAM)

# Run with debug info
dbg: $(target_dbg)
	DEBUG=TRUE ./$(target_dbg) $(TURING_PROGRAM)

# Run via GDB
gdb: $(target_dbg)
	DEBUG=TRUE gdb $(target_dbg)

# Remove temporary files
clean: $(builddir) $(dbgdir)
	-rm $(builddir)/* $(dbgdir)/*

.PHONY:all run clean gdb dbg

