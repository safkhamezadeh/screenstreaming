package capture

import (
	"image"
	"log"

	"github.com/kbinani/screenshot"
)

func Screenshot(width int, height int) (*image.RGBA, error) {

	bounds := screenshot.GetDisplayBounds(0)
	img, err := screenshot.CaptureRect(bounds)

	if err != nil {
		log.Fatalf("err %v", err)
	}

	return img, nil
}
