license=LICENSE
# Turingo Terminal Program { { {
name=turingo
builddir=build
testresultdir=test-results
target=$(builddir)/$(name)
target_dbg=$(builddir)/$(name)-dbg
go_files=$(wildcard ./*.go ./**/*.go)
# } } }

# Turing Computer stuff { { {
compdir=turing-computer
comp_files=$(wildcard $(compdir)/*.tm $(compdir)/**/*.tm )
# } } }

# Website and WASM stuff { { {
webname=turingo.wasm
webdir=$(name)-web
webstaticdir=$(webdir)/static
webbuilddir=$(webstaticdir)/build
cytoscapejs=$(webbuilddir)/cytoscape.min.js
hugobuilddir=$(webdir)/public
targetwasm=$(webbuilddir)/$(webname)
targetweb=$(hugobuilddir)
wasmjs=$(webbuilddir)/wasm_exec.js

web_comp_files=$(patsubst %,$(webbuilddir)/%,$(comp_files))

wasm_files=$(wildcard $(webdir)/wasm/*.go $(webdir)/wasm/**/*.go)
web_files=$(wildcard $(webdir)/static/* $(webdir)/static/**/* $(webdir)/content/* $(webdir)/content/**/* $(webdir)/layouts/* $(webdir)/layouts/**/* )

# } } }

BUILDLDFLAGS=-s -w

TM_UNITTESTS=$(wildcard unittests/*.tm unittests/**/*.tm)
TM_UNITTEST_INCLUDE_FLAGS= -I ./turing-computer -I ./turing-programs/turingo
TM_UNITTEST_RESULTS_PASS=$(patsubst unittests/%.tm,$(testresultdir)/%.pass,$(TM_UNITTESTS))
TM_UNITTEST_RESULTS_FAIL=$(patsubst %.pass,%.fail,$(TM_UNITTEST_RESULTS_PASS))

all: $(target) $(target_dbg)

$(testresultdir) $(builddir) $(webbuilddir) $(webbuilddir)/$(compdir) $(dir $(wasmjs)):
	- mkdir -p $@

# Pure turingo and terminal stuff { { {

install: $(build)
	go install -ldflags="$(BUILDLDFLAGS)" .

# Remove debug information from the build
$(target): $(builddir) $(go_files)
	go build -ldflags="$(BUILDLDFLAGS)" -o $@ main.go

# Keep debug information in the build
$(target_dbg): $(builddir) $(go_files)
	go build -o $@ main.go

$(testresultdir)/%.pass: ./unittests/%.tm $(testresultdir) $(target_dbg) $(testresultdir)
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

# Copy turing-computer to static web site
$(webbuilddir)/$(compdir)/%.tm: $(compdir)/%.tm $(webbuilddir)/$(compdir)
	cp $< $@

$(webbuilddir)/LICENSE: $(license) $(webbuilddir)
	cp $< $@

# Obtain js for graph rendering
$(cytoscapejs): $(dir $(webbuilddir))
	curl https://cdn.jsdelivr.net/npm/cytoscape@3.35.0/dist/cytoscape.min.js > $@

$(wasmjs): $(dir $(wasmjs))
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" $@

$(targetwasm): $(webbuilddir)/LICENSE $(web_comp_files) $(go_files) $(wasm_files) $(wasmjs)
	GOOS=js GOARCH=wasm go build -o $@ ./$(webdir)/wasm

$(targetweb): $(targetwasm) $(cytoscapejs) $(web_files) $(web_comp_files)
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
