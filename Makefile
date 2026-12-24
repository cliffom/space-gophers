GO ?= go
GAME := ./cmd/space-gophers

.PHONY: build run demo test verify-pixels bench bench-input bench-clock bench-wave bench-projectiles bench-components compare-graphics clean

build:
	$(GO) build -o bin/ $(GAME)

run:
	$(GO) run $(GAME)

demo:
	$(GO) run $(GAME) -demo

test:
	$(GO) test ./...

verify-pixels:
	$(GO) test -count=1 -v -run '^Test(RenderHashes|FullReplay|ScreenTransitions|DemoBanner|AnimationRedraw|HUDNumbers|QuitPrompt)$$' $(GAME)

bench:
	$(GO) test -run '^$$' -bench . -benchmem $(GAME)

bench-input:
	$(GO) test -run '^Test(Mouse|Gamepad|ScreenTransitions|SimulationClockBufferedInput)' -bench '^BenchmarkReadInput$$' -benchmem -benchtime=450ms $(GAME)

bench-clock:
	$(GO) test -run '^Test(SimulationClock|GamepadDisconnectBetweenTicks|AnimationRedraw|DemoClearsWave)' -bench '^Benchmark(SimulationClock|ClockReplay)$$' -benchmem -benchtime=450ms $(GAME)

bench-wave:
	$(GO) test -run '^$$' -bench '^BenchmarkFullWave$$' -benchmem -benchtime=3x $(GAME)

bench-projectiles:
	$(GO) test -run '^TestProjectileSequence$$' -bench '^Benchmark(Shots|Projectiles)$$' -benchmem -benchtime=450ms $(GAME)

bench-components:
	$(GO) test -run '^$$' -bench '^Benchmark(MakeBuiltinSprites|MakeFonts|Ship|Hearts|Shots|Projectiles|Text|HUD|HUDNumbers|Shelters|SkyGradient|Planet|TitleLettering|Pilot|Mountains|Moon|Saucer)$$' -benchmem $(GAME)

compare-graphics:
	@GO="$(GO)" bash scripts/compare-graphics.sh

clean:
	$(RM) bin/space-gophers bin/space-gophers.exe
