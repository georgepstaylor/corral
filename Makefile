BIN     := ./corral
INSTALL := $(HOME)/.local/bin/corral

.PHONY: build install run clean

build:
	go build -o $(BIN) .

install: build
	@mkdir -p $(dir $(INSTALL))
	@# rm + fresh copy avoids macOS reusing a stale codesign/quarantine cache
	@# entry on the install path, which caused SIGKILL on exec previously.
	@rm -f $(INSTALL)
	@cp $(BIN) $(INSTALL)
	@xattr -c $(INSTALL) 2>/dev/null || true
	@codesign --force --sign - $(INSTALL) 2>/dev/null || true
	@echo "Installed $(INSTALL)"

run:
	go run .

clean:
	rm -f $(BIN)
