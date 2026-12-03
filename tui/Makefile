# TUI build. Always builds with all features (write support included).
GO ?= go
SOURCES := $(shell find cmd internal -name '*.go')

bin/tcc-tui: $(SOURCES)
	$(GO) build -o $@ ./cmd/tcc-tui

tui: bin/tcc-tui

clean:
	rm -rf bin/tcc-tui

.PHONY: tui clean
