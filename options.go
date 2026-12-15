package skin

import (
	"image/color"
	"math"
)

const (
	// maxAntialias is the most samples taken along each axis of a pixel to smooth the edges of a render
	maxAntialias int = 8
)

// Options are how a render draws the player, whatever the view. The zero value draws every part with its overlay, at
// a scale of 1, without shading or antialiasing, on a transparent background.
type Options struct {
	// Scale is the size of a skin pixel in the image, in pixels. Zero and negative values are treated as 1. Flat views
	// line up with the pixels of the image at whole scales.
	Scale float64
	// HideOverlay are the parts whose overlay, the outer layer of the skin, is not drawn.
	HideOverlay Parts
	// Pose is how the head, arms and legs are turned.
	Pose Pose
	// Shading darkens the sides of the player that face away from the light, from 0 for none to 1 for the shading
	// the game gives blocks: full brightness on top, 80% on the front and back, 60% on the sides and 50% underneath.
	Shading float64
	// Antialias smooths the edges by averaging this many samples along each axis of every pixel, which takes about
	// the square of as many times as long and as much memory while rendering. 0 and 1 take a single sample, and values
	// above 8 are treated as 8.
	Antialias int
	// Background is the color drawn behind the player. Nil leaves it transparent.
	Background color.Color
	// Padding is the space left around the player on every side, in pixels.
	Padding int
	// Square widens or heightens the image to a square, with the player in the middle.
	Square bool
}

// scale returns the size of a skin pixel in the image, which is 1 unless the scale of the options is positive and
// finite.
func (o Options) scale() float64 {
	if o.Scale > 0 && !math.IsInf(o.Scale, 1) {
		return o.Scale
	}

	return 1
}
