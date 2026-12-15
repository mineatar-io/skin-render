package skin

import (
	"image"
)

// RenderHead renders a 3-dimensional image of the head of a Minecraft player's skin.
// It panics if img is not a 64x32 or 64x64 Minecraft skin.
func RenderHead(img image.Image, opts Options) *image.NRGBA {
	if err := validateSkin(img); err != nil {
		panic(err)
	}

	canvas := newIsometricCanvas(opts.Scale, headBounds)

	drawHead(canvas, convertToNRGBA(img), opts.Overlay)

	if opts.Square {
		return squareAndCenter(canvas.Image)
	}

	return canvas.Image
}

// drawHead draws the head of the skin onto the canvas, along with the overlay floating around it if enabled.
func drawHead(canvas *isometricCanvas, skin *image.NRGBA, overlay bool) {
	canvas.DrawCuboid(headCuboid, cuboidTextures{
		Front: removeTransparency(extract(skin, HeadFront)),
		Right: removeTransparency(extract(skin, HeadRight)),
		Top:   removeTransparency(extract(skin, HeadTop)),
	})

	if !overlay {
		return
	}

	overlaySkin := fixTransparency(skin)

	canvas.DrawCuboid(headCuboid.Inflate(headOverlayInflation), cuboidTextures{
		Front:  extract(overlaySkin, HeadOverlayFront),
		Back:   extract(overlaySkin, HeadOverlayBack),
		Right:  extract(overlaySkin, HeadOverlayRight),
		Left:   extract(overlaySkin, HeadOverlayLeft),
		Top:    extract(overlaySkin, HeadOverlayTop),
		Bottom: extract(overlaySkin, HeadOverlayBottom),
	})
}
