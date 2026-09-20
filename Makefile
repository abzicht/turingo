name=turingo
builddir=build
testresultdir=test-results
target=$(builddir)/$(name)
target_dbg=$(builddir)/$(name)_dbg

go_files=$(wildcard ./*.go ./**/*.go)
TM_UNITTESTS=$(wildcard ./turing-computer/unittests/*.tm)

BUILDLDFLAGS=-s -w
TM_UNITTEST_RESULTS_PASS=$(patsubst %.tm,./$(testresultdir)/%.pass,$(notdir $(TM_UNITTESTS)))
TM_UNITTEST_RESULTS_FAIL=$(patsubst %.pass,%.fail,$(TM_UNITTEST_RESULTS_PASS))

all: $(target) $(target_dbg)


$(testresultdir) $(builddir):
	mkdir $@

install: $(build)
	go install -ldflags="$(BUILDLDFLAGS)" .

# Remove debug information from the build
$(target): $(builddir) $(go_files)
	go build -ldflags="$(BUILDLDFLAGS)" -o $@ main.go

# Keep debug information in the build
$(target_dbg): $(builddir) $(go_files)
	go build -o $@ main.go

$(TM_UNITTEST_RESULTS_PASS): $(TM_UNITTESTS) $(testresultdir) $(target_dbg)
	- rm $(patsubst %.pass,%.fail,$@)
	cd turing-computer && \
		../$(target_dbg) -log-level=debug -no-ui --program unittests/$(notdir $(basename $@)).tm 2>&1 > ../$@; \
		if [ "$$?" != "0" ]; then mv ../$@ ../$(patsubst %.pass,%.fail,$@) && exit 1; fi

tm_unittest: $(TM_UNITTEST_RESULTS_PASS)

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
	-rm $(builddir)/* $(testresultdir)/*

.PHONY:install run clean gdb dbg tm_unittest
