BIN := g203-ui

.PHONY: build test run install clean

build:
	go build -o $(BIN) .

test:
	go test ./...

run: build
	./$(BIN)

install: build
	mkdir -p $(HOME)/.local/bin $(HOME)/.local/share/applications
	install -m755 $(BIN) $(HOME)/.local/bin/
	install -m644 g203-ui.desktop $(HOME)/.local/share/applications/

clean:
	rm -f $(BIN)
