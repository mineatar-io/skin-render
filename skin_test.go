package skin_test

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/mineatar-io/skin-render/v3"
)

func TestNewRejectsInvalidDimensions(t *testing.T) {
	for _, size := range []image.Point{{64, 48}, {32, 32}, {128, 128}, {64, 65}, {63, 64}, {0, 0}} {
		if _, err := skin.New(image.NewNRGBA(image.Rectangle{Max: size}), skin.SkinOptions{}); err == nil {
			t.Errorf("a %s skin was accepted", size)
		}
	}

	for _, size := range []image.Point{{64, 64}, {64, 32}} {
		if _, err := skin.New(image.NewNRGBA(image.Rectangle{Max: size}), skin.SkinOptions{}); err != nil {
			t.Errorf("a %s skin was rejected: %v", size, err)
		}
	}
}

func TestNewMakesBaseLayerOpaque(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 64))

	fillRect(img, img.Rect, color.NRGBA{R: 10, G: 20, B: 30, A: 0})

	texture := mustNew(t, img, skin.SkinOptions{}).Image()

	// Every pixel of a skin is in a region of either the base layer or the overlay
	for y := range 64 {
		for x := range 64 {
			expected := color.NRGBA{R: 10, G: 20, B: 30, A: 255}

			if isOverlay(x, y) {
				expected.A = 0
			}

			if c := texture.NRGBAAt(x, y); c != expected {
				t.Fatalf("pixel (%d, %d) is %v, expected %v", x, y, c, expected)
			}
		}
	}
}

func TestNewDiscardsFaintOverlay(t *testing.T) {
	img := skin.Default(skin.SkinOptions{}).Image()

	img.SetNRGBA(40, 8, color.NRGBA{R: 255, A: 25})
	img.SetNRGBA(41, 8, color.NRGBA{R: 255, A: 26})

	texture := mustNew(t, img, skin.SkinOptions{}).Image()

	if c := texture.NRGBAAt(40, 8); c.A != 0 {
		t.Errorf("pixel with an alpha of 25 was kept as %v", c)
	}

	if c := texture.NRGBAAt(41, 8); c != (color.NRGBA{R: 255, A: 26}) {
		t.Errorf("pixel with an alpha of 26 was changed to %v", c)
	}
}

func TestNewMirrorsLegacyLimbs(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 64, 32))

	fillRect(img, img.Rect, color.NRGBA{A: 255})
	// The outer and inner sides of the right arm, and the column of the front of the right leg on the player's right
	fillRect(img, image.Rect(40, 20, 44, 32), markerColor)
	fillRect(img, image.Rect(48, 20, 52, 32), otherColor)
	fillRect(img, image.Rect(4, 20, 5, 32), markerColor)

	texture := mustNew(t, img, skin.SkinOptions{}).Image()
	checks := []struct {
		name   string
		region image.Rectangle
		color  color.NRGBA
	}{
		{"outer side of the left arm", image.Rect(40, 52, 44, 64), markerColor},
		{"inner side of the left arm", image.Rect(32, 52, 36, 64), otherColor},
		{"column of the front of the left leg on the player's left", image.Rect(23, 52, 24, 64), markerColor},
	}

	for _, check := range checks {
		for y := check.region.Min.Y; y < check.region.Max.Y; y++ {
			for x := check.region.Min.X; x < check.region.Max.X; x++ {
				if c := texture.NRGBAAt(x, y); c != check.color {
					t.Fatalf("%s has %v at (%d, %d), expected %v", check.name, c, x, y, check.color)
				}
			}
		}
	}

	if c := texture.NRGBAAt(20, 52); c == markerColor {
		t.Error("front of the left leg was not mirrored")
	}
}

func TestNewClearsOpaqueLegacyOverlay(t *testing.T) {
	opaque := image.NewNRGBA(image.Rect(0, 0, 64, 32))

	fillRect(opaque, opaque.Rect, markerColor)

	if c := mustNew(t, opaque, skin.SkinOptions{}).Image().NRGBAAt(40, 8); c.A != 0 {
		t.Errorf("opaque overlay of a legacy skin was kept as %v", c)
	}

	opaque.SetNRGBA(63, 31, color.NRGBA{})

	if c := mustNew(t, opaque, skin.SkinOptions{}).Image().NRGBAAt(40, 8); c != markerColor {
		t.Errorf("overlay of a legacy skin with a transparent pixel was changed to %v", c)
	}

	modern := image.NewNRGBA(image.Rect(0, 0, 64, 64))

	fillRect(modern, modern.Rect, markerColor)

	if c := mustNew(t, modern, skin.SkinOptions{}).Image().NRGBAAt(40, 8); c != markerColor {
		t.Errorf("opaque overlay of a 64x64 skin was changed to %v", c)
	}
}

func TestNewReadsAnyImage(t *testing.T) {
	var (
		texture  *image.NRGBA = skin.Default(skin.SkinOptions{}).Image()
		expected *image.NRGBA = skin.Default(skin.SkinOptions{}).RenderBody(skin.Options{Scale: 2})
		rgba     *image.RGBA  = image.NewRGBA(texture.Rect)
		canvas   *image.NRGBA = image.NewNRGBA(image.Rect(0, 0, 128, 128))
	)

	draw.Draw(rgba, rgba.Rect, texture, image.Point{}, draw.Src)
	draw.Draw(canvas, image.Rect(32, 32, 96, 96), texture, image.Point{}, draw.Src)

	inputs := map[string]image.Image{
		"RGBA image":  rgba,
		"sub-image":   canvas.SubImage(image.Rect(32, 32, 96, 96)),
		"generic one": image.Image(rgbaOnly{rgba}),
	}

	for name, img := range inputs {
		if output := mustNew(t, img, skin.SkinOptions{}).RenderBody(skin.Options{Scale: 2}); !bytes.Equal(output.Pix, expected.Pix) {
			t.Errorf("skin read from a %s renders differently", name)
		}
	}
}

func TestImageReturnsCopy(t *testing.T) {
	s := skin.Default(skin.SkinOptions{})
	img := s.Image()

	fillRect(img, img.Rect, markerColor)

	if c := s.Image().NRGBAAt(8, 8); c == markerColor {
		t.Error("changing the image changed the skin")
	}
}

func TestDefault(t *testing.T) {
	if skin.Default(skin.SkinOptions{}).Slim() {
		t.Error("Steve is slim")
	}

	if !skin.Default(skin.SkinOptions{Slim: true}).Slim() {
		t.Error("Alex is not slim")
	}

	if first, second := skin.Default(skin.SkinOptions{Slim: true}), skin.Default(skin.SkinOptions{Slim: true}); first != second {
		t.Error("default skin is prepared again every time")
	}
}

// rgbaOnly hides the type of an image, which New reads through its generic image.Image methods.
type rgbaOnly struct {
	image.Image
}
