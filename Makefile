BIN     := ./wr
INSTALL := $(HOME)/.local/bin/wr

.PHONY: build install run clean

build:
	go build -o $(BIN) .

install: build
	mkdir -p $(dir $(INSTALL))
	cp $(BIN) $(INSTALL)

run:
	go run .

clean:
	rm -f $(BIN)
