package skin_test

import (
	"image"
	"image/color"
	"image/draw"

	"github.com/mineatar-io/skin-render"
)

var (
	testMarkerColor color.NRGBA = color.NRGBA{R: 255, G: 0, B: 255, A: 255}
	testOtherColor  color.NRGBA = color.NRGBA{R: 0, G: 255, B: 255, A: 255}
)

// cloneDefaultSkin returns a modifiable copy of a default skin.
func cloneDefaultSkin(slim bool) *image.NRGBA {
	src := skin.GetDefaultSkin(slim)
	output := image.NewNRGBA(src.Bounds())

	draw.Draw(output, output.Bounds(), src, image.Point{}, draw.Src)

	return output
}

// fillRect fills the rectangle of the image with a single color.
func fillRect(img *image.NRGBA, r image.Rectangle, c color.NRGBA) {
	draw.Draw(img, r, image.NewUniform(c), image.Point{}, draw.Src)
}

// countColor returns the number of pixels in the image that are exactly the color.
func countColor(img *image.NRGBA, c color.NRGBA) int {
	count := 0

	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			if img.NRGBAAt(x, y) == c {
				count++
			}
		}
	}

	return count
}
