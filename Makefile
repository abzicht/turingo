name=turingo
builddir=build
testresultdir=test-results
target=$(builddir)/$(name)
target_dbg=$(builddir)/$(name)-dbg

webname=turingo.wasm
webdir=$(name)-web
webstaticdir=$(webdir)/static
webbuilddir=$(webstaticdir)/build
hugobuilddir=$(webdir)/public
targetwasm=$(webbuilddir)/$(webname)
targetweb=$(hugobuilddir)
wasmjs=$(webstaticdir)/js/wasm_exec.js

go_files=$(wildcard ./*.go ./**/*.go)
wasm_files=$(wildcard ./turingo-web/wasm/*.go ./turingo-web/wasm/**/*.go)
web_files=$(wildcard ./turingo-web/static/* ./turingo-web/static/**/* ./turingo-web/content/* ./turingo-web/content/**/* ./turingo-web/layouts/* ./turingo-web/layouts/**/* )

BUILDLDFLAGS=-s -w

TM_UNITTESTS=$(wildcard unittests/*.tm unittests/**/*.tm)
TM_UNITTEST_INCLUDE_FLAGS= -I ./turing-computer -I ./turing-programs/turingo
TM_UNITTEST_RESULTS_PASS=$(patsubst unittests/%.tm,$(testresultdir)/%.pass,$(TM_UNITTESTS))
TM_UNITTEST_RESULTS_FAIL=$(patsubst %.pass,%.fail,$(TM_UNITTEST_RESULTS_PASS))

all: $(target) $(target_dbg)

$(testresultdir) $(builddir) $(webbuilddir):
	- mkdir $@

# Pure turingo and terminal stuff { { {

install: $(build)
	go install -ldflags="$(BUILDLDFLAGS)" .

# Remove debug information from the build
$(target): $(builddir) $(go_files)
	go build -ldflags="$(BUILDLDFLAGS)" -o $@ main.go

# Keep debug information in the build
$(target_dbg): $(builddir) $(go_files)
	go build -o $@ main.go

$(testresultdir)/%.pass: ./unittests/%.tm $(testresultdir) $(target_dbg)
	mkdir -p $(dir $@)
	- rm $(patsubst %.pass,%.fail,$@)
	./$(target_dbg) $(TM_UNITTEST_INCLUDE_FLAGS) -log-level=debug -no-ui --program $< > $@ 2>&1; \
		if [ "$$?" != "0" ]; then mv $@ $(patsubst %.pass,%.fail,$@) && exit 1; fi

unittest: $(TM_UNITTEST_RESULTS_PASS)

# Run a clean build
run: $(target)
	./$(target) $(ARGS)

# Run with debug info
dbg: $(target_dbg)
	DEBUG=TRUE ./$(target_dbg) $(ARGS)

# Run via GDB
gdb: $(target_dbg)
	DEBUG=TRUE gdb $(target_dbg)

# } } }

# Website and WASM stuff { { {

$(wasmjs):
	- mkdir -p $(dir $@)
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" $@

$(targetwasm): $(webbuilddir) $(go_files) $(wasm_files) $(wasmjs)
	GOOS=js GOARCH=wasm go build -o $@ ./$(webdir)/wasm

$(targetweb): $(targetwasm) $(web_files)
	hugo --source $(webdir)
web: $(targetweb)

run_web: $(targetweb)
	hugo --source $(webdir) server

# } } }

# Remove temporary files
clean: $(builddir)
	-rm $(target) $(target_dbg) $(TM_UNITTEST_RESULTS_PASS) $(targetwasm) $(wasmjs)
	-rm -rf $(hugobuilddir)

.PHONY:install run clean gdb dbg unittest web run_web
