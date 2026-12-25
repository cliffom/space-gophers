GO ?= go
GAME := ./cmd/space-gophers

.PHONY: build run demo test verify-pixels export-sprites preview-sprites verify-sprites diagnose-pixels bench bench-input bench-clock bench-wave bench-projectiles bench-components compare-graphics clean

build:
	$(GO) build -o bin/ $(GAME)

run:
	$(GO) run $(GAME)

demo:
	$(GO) run $(GAME) -demo

test:
	$(GO) test ./...

verify-sprites:
	$(GO) test -tags=artwork -count=1 -run '^TestSprite(RoundTrip|ImportErrors)$$' $(GAME)

export-sprites:
	@set -e; mkdir -p benchmark-results; \
	out=$$(mktemp -d "$$PWD/benchmark-results/sprites-XXXXXXXX"); \
	$(GO) test -tags=artwork -count=1 -v -run '^TestSpriteRoundTrip$$' $(GAME) -args "-export-sprites=$$out"

preview-sprites:
	@test -n "$$SPRITES" || { echo 'Usage: make preview-sprites SPRITES=directory'; exit 2; }
	@dir=$$(cd "$$SPRITES" && pwd) && \
	$(GO) test -tags=artwork -count=1 -v -run '^TestSpriteRoundTrip$$' $(GAME) -args "-preview-sprites=$$dir"

diagnose-pixels:
	@GO="$(GO)" bash scripts/diagnose-pixels.sh

verify-pixels: verify-sprites
	$(GO) test -count=1 -v -run '^Test(RenderHashes|PlayfieldBackground|PilotFrames|FullReplay|ScreenTransitions|DemoBanner|AnimationRedraw|HUDNumbers|RetainedHUD.*|QuitPrompt)$$' $(GAME)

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
	$(GO) test -run '^$$' -bench '^Benchmark(MakeBuiltinSprites|MakeBugSprites|PreparePilot|PrepareSaucer|PrepareArtwork|MakeFonts|Ship|Hearts|Shots|Projectiles|Text|HUD|HUDWave|HUDNumbers|Shelters|SkyGradient|Playfield|NewPen|Planet|TitleLettering|Pilot|Mountains|Moon|Saucer)$$' -benchmem $(GAME)

compare-graphics:
	@GO="$(GO)" bash scripts/compare-graphics.sh

clean:
	$(RM) bin/space-gophers bin/space-gophers.exe
