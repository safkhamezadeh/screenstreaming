package main

import (
	"fmt"

	"github.com/kbinani/screenshot"
	"github.com/safkhamezadeh/screenstreaming/io"
)

func main() {
	bounds := screenshot.GetDisplayBounds(0)
	img, err := screenshot.CaptureRect(bounds)
	if err != nil {
		fmt.Println("Could not take screenshot:", err)
		return
	}

	// Save it in a folder called "test" next to where you run the program.
	path, err := io.SaveImage(img, "test")
	if err != nil {
		fmt.Println("Could not save image:", err)
		return
	}

	fmt.Println("Saved to", path)
}
