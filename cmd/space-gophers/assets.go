package main

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/png"

	graphics "github.com/cliffom/turbo-graphics"
)

// List the required artwork explicitly so a missing file fails the build.
//
//go:embed assets/pilot.png assets/saucer.png
//go:embed assets/bugs.png assets/ships.png assets/space.png assets/gophers.png
var artworkFiles embed.FS

// Decode once during package initialization. Invalid built-in art is a build
// defect, so report the filename before the game opens a window.
func loadArtwork(name string, w, h int) *graphics.Canvas {
	data, err := artworkFiles.ReadFile("assets/" + name)
	if err != nil {
		panic(err)
	}
	sheet, err := importSprite(data, image.Pt(w, h))
	if err != nil {
		panic(fmt.Errorf("assets/%s: %w", name, err))
	}
	return sheet
}

// Each frame occupies the full width of the sheet, from top to bottom.
func loadFrames(name string, frames []*graphics.Canvas, w, h int) {
	sheet := loadArtwork(name, w, h*len(frames))
	for i := range frames {
		frame, err := sheet.View(image.Rect(0, i*h, w, (i+1)*h))
		if err != nil {
			panic(err)
		}
		frames[i] = frame
	}
}

func importSprite(data []byte, size image.Point) (*graphics.Canvas, error) {
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if image.Pt(cfg.Width, cfg.Height) != size {
		return nil, fmt.Errorf("got %d×%d, want %d×%d", cfg.Width, cfg.Height, size.X, size.Y)
	}
	im, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return graphics.NewFromImage(im)
}
