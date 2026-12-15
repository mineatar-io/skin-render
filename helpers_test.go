package skin_test

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"
	"testing"

	"github.com/mineatar-io/skin-render/v3"
)

var (
	// writeRenders is whether tests write their renders to PNG files, which WRITE_RENDERS=true turns on
	writeRenders bool = os.Getenv("WRITE_RENDERS") == "true"
	// markerColor and otherColor are colors the default skins do not use, painted onto skins to find in renders
	markerColor color.NRGBA = color.NRGBA{R: 255, G: 0, B: 255, A: 255}
	otherColor  color.NRGBA = color.NRGBA{R: 0, G: 255, B: 255, A: 255}
)

// mustNew returns the skin of the image prepared with the options, failing the test if the image is not a valid skin.
func mustNew(t testing.TB, img image.Image, opts skin.SkinOptions) *skin.Skin {
	t.Helper()

	s, err := skin.New(img, opts)

	if err != nil {
		t.Fatal(err)
	}

	return s
}

// modelName returns the name of the default skin of the slim or regular player model.
func modelName(slim bool) string {
	if slim {
		return "Alex"
	}

	return "Steve"
}

// patternImage returns a skin whose pixels all differ, with a third of the pixels of its overlay transparent, so that
// a render shows where every pixel of the skin went.
func patternImage() *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 64))

	for y := range 64 {
		for x := range 64 {
			c := color.NRGBA{R: uint8(x * 4), G: uint8(y * 4), B: uint8(64 + (x+y)%3*64), A: 255}

			if isOverlay(x, y) && (x+y)%3 == 0 {
				c.A = 0
			}

			img.SetNRGBA(x, y, c)
		}
	}

	return img
}

// isOverlay returns whether the pixel of a skin is in a region holding the overlay.
func isOverlay(x, y int) bool {
	p := image.Pt(x, y)

	return p.In(image.Rect(32, 0, 64, 16)) ||
		p.In(image.Rect(0, 32, 64, 48)) ||
		p.In(image.Rect(0, 48, 16, 64)) ||
		p.In(image.Rect(48, 48, 64, 64))
}

// fillRect fills the rectangle of the image with the color, keeping its red, green and blue even if it is
// transparent.
func fillRect(img *image.NRGBA, r image.Rectangle, c color.NRGBA) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.SetNRGBA(x, y, c)
		}
	}
}

// countColor returns the number of pixels of the image that are exactly the color.
func countColor(img *image.NRGBA, c color.NRGBA) int {
	count := 0

	for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
		for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
			if img.NRGBAAt(x, y) == c {
				count++
			}
		}
	}

	return count
}

// colorBounds returns the smallest rectangle holding every pixel of the image that is exactly the color.
func colorBounds(img *image.NRGBA, c color.NRGBA) image.Rectangle {
	bounds := image.Rectangle{}

	for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
		for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
			if img.NRGBAAt(x, y) == c {
				bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}

	return bounds
}

// opaqueBounds returns the smallest rectangle holding every pixel of the image that is not fully transparent.
func opaqueBounds(img *image.NRGBA) image.Rectangle {
	bounds := image.Rectangle{}

	for y := img.Rect.Min.Y; y < img.Rect.Max.Y; y++ {
		for x := img.Rect.Min.X; x < img.Rect.Max.X; x++ {
			if img.NRGBAAt(x, y).A != 0 {
				bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}

	return bounds
}

// writeRender writes the render to a PNG file named after the test, if WRITE_RENDERS is true.
func writeRender(t *testing.T, img image.Image) {
	t.Helper()

	if !writeRenders {
		return
	}

	f, err := os.Create("render_" + strings.NewReplacer("/", "_", " ", "_").Replace(t.Name()) + ".png")

	if err != nil {
		t.Fatal(err)
	}

	if err = png.Encode(f, img); err != nil {
		f.Close()

		t.Fatal(err)
	}

	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
}
