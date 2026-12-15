package skin

import (
	"image"
)

// RenderBody renders a 3-dimensional image of the full body of a Minecraft player's skin.
// It panics if img is not a 64x32 or 64x64 Minecraft skin.
func RenderBody(img image.Image, opts Options) *image.NRGBA {
	if err := validateSkin(img); err != nil {
		panic(err)
	}

	var (
		skin          *image.NRGBA     = convertToNRGBA(img)
		isOldSkin     bool             = IsOldSkin(skin)
		canvas        *isometricCanvas = newIsometricCanvas(opts.Scale, bodyBounds)
		rightArm      cuboid           = rightArmCuboid(opts.Slim)
		leftArm       cuboid           = leftArmCuboid(opts.Slim)
		frontLeftArm  *image.NRGBA     = nil
		topLeftArm    *image.NRGBA     = nil
		frontRightArm *image.NRGBA     = removeTransparency(extract(skin, GetRightArmFront(opts.Slim)))
		topRightArm   *image.NRGBA     = removeTransparency(extract(skin, GetRightArmTop(opts.Slim)))
		frontLeftLeg  *image.NRGBA     = nil
		frontRightLeg *image.NRGBA     = removeTransparency(extract(skin, RightLegFront))
	)

	if isOldSkin {
		frontLeftArm = flipHorizontal(frontRightArm)
		topLeftArm = flipHorizontal(topRightArm)
		frontLeftLeg = flipHorizontal(frontRightLeg)
	} else {
		frontLeftArm = removeTransparency(extract(skin, GetLeftArmFront(opts.Slim)))
		topLeftArm = removeTransparency(extract(skin, GetLeftArmTop(opts.Slim)))
		frontLeftLeg = removeTransparency(extract(skin, LeftLegFront))
	}

	// Only the sides of the base layer that are not covered by another part are drawn
	canvas.DrawCuboid(rightLegCuboid, cuboidTextures{
		Front: frontRightLeg,
		Right: removeTransparency(extract(skin, RightLegRight)),
	})

	canvas.DrawCuboid(leftLegCuboid, cuboidTextures{Front: frontLeftLeg})

	canvas.DrawCuboid(torsoCuboid, cuboidTextures{Front: removeTransparency(extract(skin, TorsoFront))})

	canvas.DrawCuboid(rightArm, cuboidTextures{
		Front: frontRightArm,
		Right: removeTransparency(extract(skin, RightArmRight)),
		Top:   topRightArm,
	})

	canvas.DrawCuboid(leftArm, cuboidTextures{
		Front: frontLeftArm,
		Top:   topLeftArm,
	})

	// Legacy skins have no overlay outside of the head, and modern skins need no transparency fix
	if opts.Overlay && !isOldSkin {
		canvas.DrawCuboid(rightLegCuboid.Inflate(bodyOverlayInflation), cuboidTextures{
			Front:  extract(skin, RightLegOverlayFront),
			Back:   extract(skin, RightLegOverlayBack),
			Right:  extract(skin, RightLegOverlayRight),
			Left:   extract(skin, RightLegOverlayLeft),
			Top:    extract(skin, RightLegOverlayTop),
			Bottom: extract(skin, RightLegOverlayBottom),
		})

		canvas.DrawCuboid(leftLegCuboid.Inflate(bodyOverlayInflation), cuboidTextures{
			Front:  extract(skin, LeftLegOverlayFront),
			Back:   extract(skin, LeftLegOverlayBack),
			Right:  extract(skin, LeftLegOverlayRight),
			Left:   extract(skin, LeftLegOverlayLeft),
			Top:    extract(skin, LeftLegOverlayTop),
			Bottom: extract(skin, LeftLegOverlayBottom),
		})

		canvas.DrawCuboid(torsoCuboid.Inflate(bodyOverlayInflation), cuboidTextures{
			Front:  extract(skin, TorsoOverlayFront),
			Back:   extract(skin, TorsoOverlayBack),
			Right:  extract(skin, TorsoOverlayRight),
			Left:   extract(skin, TorsoOverlayLeft),
			Top:    extract(skin, TorsoOverlayTop),
			Bottom: extract(skin, TorsoOverlayBottom),
		})

		canvas.DrawCuboid(rightArm.Inflate(bodyOverlayInflation), cuboidTextures{
			Front:  extract(skin, GetRightArmOverlayFront(opts.Slim)),
			Back:   extract(skin, GetRightArmOverlayBack(opts.Slim)),
			Right:  extract(skin, RightArmOverlayRight),
			Left:   extract(skin, GetRightArmOverlayLeft(opts.Slim)),
			Top:    extract(skin, GetRightArmOverlayTop(opts.Slim)),
			Bottom: extract(skin, GetRightArmOverlayBottom(opts.Slim)),
		})

		canvas.DrawCuboid(leftArm.Inflate(bodyOverlayInflation), cuboidTextures{
			Front:  extract(skin, GetLeftArmOverlayFront(opts.Slim)),
			Back:   extract(skin, GetLeftArmOverlayBack(opts.Slim)),
			Right:  extract(skin, LeftArmOverlayRight),
			Left:   extract(skin, GetLeftArmOverlayLeft(opts.Slim)),
			Top:    extract(skin, GetLeftArmOverlayTop(opts.Slim)),
			Bottom: extract(skin, GetLeftArmOverlayBottom(opts.Slim)),
		})
	}

	drawHead(canvas, skin, opts.Overlay)

	if opts.Square {
		return squareAndCenter(canvas.Image)
	}

	return canvas.Image
}
