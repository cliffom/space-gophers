GO ?= go
GAME := ./cmd/space-gophers

.PHONY: build run demo test verify-pixels bench bench-clock bench-wave bench-components compare-graphics clean

build:
	$(GO) build -o bin/ $(GAME)

run:
	$(GO) run $(GAME)

demo:
	$(GO) run $(GAME) -demo

test:
	$(GO) test ./...

verify-pixels:
	$(GO) test -count=1 -v -run '^Test(RenderHashes|FullReplay)$$' $(GAME)

bench:
	$(GO) test -run '^$$' -bench . -benchmem $(GAME)

bench-clock:
	$(GO) test -run '^Test(SimulationClock|GamepadDisconnectBetweenTicks)' -bench '^Benchmark(SimulationClock|ClockReplay)$$' -benchmem -benchtime=450ms $(GAME)

bench-wave:
	$(GO) test -run '^$$' -bench '^BenchmarkFullWave$$' -benchmem -benchtime=3x $(GAME)

bench-components:
	$(GO) test -run '^$$' -bench '^Benchmark(MakeBuiltinSprites|Ship|Hearts|Shots|Text|HUD|HUDNumbers|Shelters|SkyGradient|Planet|TitleLettering|Pilot|Mountains|Moon|Saucer)$$' -benchmem $(GAME)

compare-graphics:
	@GO="$(GO)" bash scripts/compare-graphics.sh

clean:
	$(RM) bin/space-gophers bin/space-gophers.exe
