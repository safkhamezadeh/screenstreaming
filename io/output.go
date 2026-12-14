package io

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"time"
)

func SaveImage(img image.Image, dir string) (string, error) {
	// Make the folder (does nothing if it already exists).
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	// Give every file a unique name based on the current time,
	// e.g. screen_20261214_195300.123.png
	name := fmt.Sprintf("screen_%s.png", time.Now().Format("20060102_150405.000"))
	path := filepath.Join(dir, name)

	// Create the empty file.
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer f.Close() // close the file when this function ends

	// Write the image into the file as PNG.
	if err := png.Encode(f, img); err != nil {
		return "", err
	}

	return path, nil
}
