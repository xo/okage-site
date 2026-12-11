// Command lottie loads the Lottie animation fire.json, draws each of its
// frames at 128 by 128 pixels, and saves them side by side in strip.png. It
// prints the number of frames and the frame rate.
package main

import (
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"log"
	"os"

	"github.com/xo/okage/lottie"
)

// size is the width and the height of each frame, in pixels.
const size = 128

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	data, err := os.ReadFile("fire.json")
	if err != nil {
		return err
	}
	// Load reads a Lottie file or a dotLottie archive.
	c, err := lottie.Load(data)
	if err != nil {
		return err
	}
	n := c.FrameCount()
	fmt.Printf("%d frames at %g frames per second\n", n, c.FrameRate)

	strip := image.NewRGBA(image.Rect(0, 0, n*size, size))
	for i := range n {
		frame, err := c.Image(i, size, size)
		if err != nil {
			return err
		}
		draw.Draw(strip, frame.Bounds().Add(image.Pt(i*size, 0)), frame, image.Point{}, draw.Over)
	}

	f, err := os.Create("strip.png")
	if err != nil {
		return err
	}
	if err := png.Encode(f, strip); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
