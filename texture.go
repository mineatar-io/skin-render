package skin

import (
	"encoding/binary"
	"image"
	"image/color"
)

const (
	// textureSize is the width and height of the texture of a skin, in pixels
	textureSize int = 64
	// legacyTextureHeight is the height of a legacy skin, which has no overlay below the head and no left arm or left
	// leg of its own
	legacyTextureHeight int = 32
	// faintAlpha is the lowest alpha of a pixel of the overlay drawn, since the game discards less opaque pixels
	faintAlpha uint32 = 26
)

var (
	// opaqueAreas are the regions of a skin holding the base layer, which the game makes fully opaque
	opaqueAreas = [...]image.Rectangle{
		image.Rect(0, 0, 32, 16),
		image.Rect(0, 16, 64, 32),
		image.Rect(16, 48, 48, 64),
	}
	// legacyOverlayArea is the region of a legacy skin the game makes transparent when it has no transparent pixel
	legacyOverlayArea image.Rectangle = image.Rect(32, 0, 64, 32)
	// legacyLimbSides are the sides of the right arm and right leg of a legacy skin, and where the game copies them,
	// mirrored, to give it a left arm and left leg. The outer side of each right limb becomes the outer side of the
	// left one, and its inner side the inner side.
	legacyLimbSides = [...]struct {
		from image.Rectangle
		to   image.Point
	}{
		{image.Rect(4, 16, 8, 20), image.Pt(20, 48)},
		{image.Rect(8, 16, 12, 20), image.Pt(24, 48)},
		{image.Rect(0, 20, 4, 32), image.Pt(24, 52)},
		{image.Rect(4, 20, 8, 32), image.Pt(20, 52)},
		{image.Rect(8, 20, 12, 32), image.Pt(16, 52)},
		{image.Rect(12, 20, 16, 32), image.Pt(28, 52)},
		{image.Rect(44, 16, 48, 20), image.Pt(36, 48)},
		{image.Rect(48, 16, 52, 20), image.Pt(40, 48)},
		{image.Rect(40, 20, 44, 32), image.Pt(40, 52)},
		{image.Rect(44, 20, 48, 32), image.Pt(36, 52)},
		{image.Rect(48, 20, 52, 32), image.Pt(32, 52)},
		{image.Rect(52, 20, 56, 32), image.Pt(44, 52)},
	}
)

// texture holds the pixels of a skin, each packed with pack().
type texture [textureSize * textureSize]uint32

// Read copies the pixels of the image, which is 64 pixels wide and at most 64 pixels high, to the top of the texture.
func (t *texture) Read(img image.Image) {
	bounds := img.Bounds()

	if src, ok := img.(*image.NRGBA); ok {
		for y := 0; y < bounds.Dy(); y++ {
			row := src.Pix[src.PixOffset(bounds.Min.X, bounds.Min.Y+y):]

			for x := range textureSize {
				t[y*textureSize+x] = binary.LittleEndian.Uint32(row[x*4:])
			}
		}

		return
	}

	for y := 0; y < bounds.Dy(); y++ {
		for x := range textureSize {
			t[y*textureSize+x] = pack(color.NRGBAModel.Convert(img.At(bounds.Min.X+x, bounds.Min.Y+y)).(color.NRGBA))
		}
	}
}

// MirrorLimbs gives a legacy skin a left arm and a left leg, copied mirrored from its right ones as the game does.
func (t *texture) MirrorLimbs() {
	for _, limb := range legacyLimbSides {
		for y := 0; y < limb.from.Dy(); y++ {
			for x := 0; x < limb.from.Dx(); x++ {
				t[(limb.to.Y+y)*textureSize+limb.to.X+x] = t[(limb.from.Min.Y+y)*textureSize+limb.from.Max.X-1-x]
			}
		}
	}
}

// ClearOpaqueOverlay makes the overlay of a legacy skin transparent if none of its pixels are, as the game does:
// legacy skins were often saved without transparency, which would cover the head with the empty overlay.
func (t *texture) ClearOpaqueOverlay() {
	for y := legacyOverlayArea.Min.Y; y < legacyOverlayArea.Max.Y; y++ {
		for x := legacyOverlayArea.Min.X; x < legacyOverlayArea.Max.X; x++ {
			if t[y*textureSize+x]>>24 < 128 {
				return
			}
		}
	}

	for y := legacyOverlayArea.Min.Y; y < legacyOverlayArea.Max.Y; y++ {
		for x := legacyOverlayArea.Min.X; x < legacyOverlayArea.Max.X; x++ {
			t[y*textureSize+x] &= 0x00ffffff
		}
	}
}

// SetOpaque makes every pixel of the region fully opaque.
func (t *texture) SetOpaque(r image.Rectangle) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			t[y*textureSize+x] |= 0xff000000
		}
	}
}

// DiscardFaint makes the pixels that are almost transparent fully transparent, since the game does not draw them.
func (t *texture) DiscardFaint() {
	for i, c := range t {
		if c>>24 < faintAlpha {
			t[i] = c & 0x00ffffff
		}
	}
}

// IsTransparent returns whether every pixel of the region is fully transparent.
func (t *texture) IsTransparent(r image.Rectangle) bool {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if t[y*textureSize+x]>>24 != 0 {
				return false
			}
		}
	}

	return true
}
