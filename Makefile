GO ?= go
GAME := ./cmd/space-gophers

.PHONY: build run demo test bench clean

build:
	$(GO) build -o bin/ $(GAME)

run:
	$(GO) run $(GAME)

demo:
	$(GO) run $(GAME) -demo

test:
	$(GO) test ./...

bench:
	$(GO) test -run '^$$' -bench . -benchmem $(GAME)

clean:
	$(RM) bin/space-gophers bin/space-gophers.exe
