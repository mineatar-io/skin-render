package skin

import "image"

// RenderFace renders a 2-dimensional image of the face of a Minecraft player's skin.
// It panics if img is not a 64x32 or 64x64 Minecraft skin.
func RenderFace(img image.Image, opts Options) *image.NRGBA {
	if err := validateSkin(img); err != nil {
		panic(err)
	}

	var (
		skin   *image.NRGBA = convertToNRGBA(img)
		output *image.NRGBA = removeTransparency(extract(skin, HeadFront))
	)

	if opts.Overlay {
		overlaySkin := fixTransparency(skin)

		composite(output, extract(overlaySkin, HeadOverlayFront), 0, 0)
	}

	return scale(output, opts.Scale)
}
