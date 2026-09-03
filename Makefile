name=turingo
builddir=build
target=$(builddir)/$(name)
target_dbg=$(builddir)/$(name)_dbg

go_files=./*.go ./**/*.go

BUILDLDFLAGS=-s -w

all: $(target) $(target_dbg)


$(builddir):
	mkdir $@

install: $(build)
	go install -ldflags="$(BUILDLDFLAGS)" .

# Remove debug information from the build
$(target): $(builddir) $(go_files)
	go build -ldflags="$(BUILDLDFLAGS)" -o $@ main.go

# Keep debug information in the build
$(target_dbg): $(builddir) $(go_files)
	go build -o $@ main.go

# Run a clean build
run: $(target)
	./$(target) $(ARGS)

# Run with debug info
dbg: $(target_dbg)
	DEBUG=TRUE ./$(target_dbg) $(ARGS)

# Run via GDB
gdb: $(target_dbg)
	DEBUG=TRUE gdb $(target_dbg)

# Remove temporary files
clean: $(builddir)
	-rm $(builddir)/*

.PHONY:install run clean gdb dbg
