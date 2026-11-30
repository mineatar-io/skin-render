package skin

import (
	"bytes"
	"fmt"
	"math"

	// Used to embed the default skin images as a variable
	_ "embed"
	"image"
	"image/draw"
	"image/png"
	"strings"
)

var (
	//go:embed steve.png
	rawSteveSkinData []byte
	//go:embed alex.png
	rawAlexSkinData []byte
	steveSkin       *image.NRGBA = nil
	alexSkin        *image.NRGBA = nil
	zeroPoint       image.Point  = image.Point{}
	// legacyOverlayArea is the area of a legacy skin that Minecraft checks for transparency, see fixTransparency()
	legacyOverlayArea image.Rectangle = image.Rect(32, 0, 64, 32)
)

func init() {
	{
		rawSteveSkin, err := png.Decode(bytes.NewReader(rawSteveSkinData))

		if err != nil {
			panic(err)
		}

		steveSkin = image.NewNRGBA(rawSteveSkin.Bounds())
		draw.Draw(steveSkin, rawSteveSkin.Bounds(), rawSteveSkin, image.Pt(0, 0), draw.Src)
	}

	{
		rawAlexSkin, err := png.Decode(bytes.NewReader(rawAlexSkinData))

		if err != nil {
			panic(err)
		}

		alexSkin = image.NewNRGBA(rawAlexSkin.Bounds())
		draw.Draw(alexSkin, rawAlexSkin.Bounds(), rawAlexSkin, image.Pt(0, 0), draw.Src)
	}
}

// IsOldSkin returns a boolean which will be true if the skin is a legacy skin, which contains missing information about the skin overlay except for the head.
func IsOldSkin(img image.Image) bool {
	return img.Bounds().Dy() < 64
}

// IsSlimFromUUID returns whether the default skin for the UUID is the slim (Alex) variant. The UUID may
// contain hyphens and upper-case characters. An invalid UUID returns false (the regular Steve variant).
// Credit: https://github.com/LapisBlue/Lapitar/blob/55ede80ce4ebb5ecc2b968164afb40f61b4cc509/mc/uuid.go#L34
func IsSlimFromUUID(uuid string) bool {
	uuid = strings.ToLower(strings.ReplaceAll(uuid, "-", ""))

	if len(uuid) != 32 {
		return false
	}

	var even [4]bool

	for i, index := range [4]int{7, 15, 23, 31} {
		value, ok := isEven(uuid[index])

		if !ok {
			return false
		}

		even[i] = value
	}

	return (even[0] != even[2]) != (even[1] != even[3])
}

// GetDefaultSkin returns the default skin for either a regular or slim variant of a Minecraft skin.
func GetDefaultSkin(slim bool) *image.NRGBA {
	if slim {
		return alexSkin
	}

	return steveSkin
}

func validateSkin(img image.Image) error {
	if img.Bounds().Dx() == 64 && (img.Bounds().Dy() == 32 || img.Bounds().Dy() == 64) {
		return nil
	}

	return fmt.Errorf("invalid skin dimensions (received=%dx%d, expected=64x32 or 64x64)", img.Bounds().Dx(), img.Bounds().Dy())
}

// convertToNRGBA returns the image as an NRGBA image whose bounds start at (0, 0), which the part
// rectangles and pixel offsets used by the renderer depend on.
func convertToNRGBA(img image.Image) *image.NRGBA {
	if res, ok := img.(*image.NRGBA); ok && res.Bounds().Min == zeroPoint {
		return res
	}

	bounds := img.Bounds()
	res := image.NewNRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(res, res.Bounds(), img, bounds.Min, draw.Src)

	return res
}

func extract(img *image.NRGBA, r image.Rectangle) *image.NRGBA {
	output := image.NewNRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))

	for x := r.Min.X; x < r.Max.X; x++ {
		for y := r.Min.Y; y < r.Max.Y; y++ {
			index := y*img.Stride + x*4
			inputColor := img.Pix[index : index+4]

			index = (y-r.Min.Y)*output.Stride + (x-r.Min.X)*4
			output.Pix[index] = inputColor[0]
			output.Pix[index+1] = inputColor[1]
			output.Pix[index+2] = inputColor[2]
			output.Pix[index+3] = inputColor[3]
		}
	}

	return output
}

func scale(img *image.NRGBA, scale int) *image.NRGBA {
	if scale < 2 {
		return img
	}

	bounds := img.Bounds().Size()
	output := image.NewNRGBA(image.Rect(0, 0, bounds.X*scale, bounds.Y*scale))

	for x := 0; x < bounds.X; x++ {
		for y := 0; y < bounds.Y; y++ {
			i := y*img.Stride + x*4
			color := img.Pix[i : i+4]

			for sx := 0; sx < scale; sx++ {
				for sy := 0; sy < scale; sy++ {
					i = (y*scale+sy)*output.Stride + (x*scale+sx)*4
					output.Pix[i] = color[0]
					output.Pix[i+1] = color[1]
					output.Pix[i+2] = color[2]
					output.Pix[i+3] = color[3]
				}
			}
		}
	}

	return output
}

func removeTransparency(img *image.NRGBA) *image.NRGBA {
	output := clone(img)

	for i, l := 0, len(output.Pix); i < l; i += 4 {
		output.Pix[i+3] = math.MaxUint8
	}

	return output
}

func flipHorizontal(src *image.NRGBA) *image.NRGBA {
	bounds := src.Bounds()
	output := image.NewNRGBA(bounds)

	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			index := y*src.Stride + x*4
			inputColor := src.Pix[index : index+4]

			index = y*output.Stride + (bounds.Max.X-x-1)*4
			output.Pix[index] = inputColor[0]
			output.Pix[index+1] = inputColor[1]
			output.Pix[index+2] = inputColor[2]
			output.Pix[index+3] = inputColor[3]
		}
	}

	return output
}

// fixTransparency applies the transparency fix Minecraft uses for legacy 64x32 skins, which were
// often saved without an alpha channel: if no pixel in the overlay area is transparent, the whole
// overlay area is treated as transparent. Modern 64x64 skins are returned unchanged, matching the game.
func fixTransparency(img *image.NRGBA) *image.NRGBA {
	if !IsOldSkin(img) {
		return img
	}

	for y := legacyOverlayArea.Min.Y; y < legacyOverlayArea.Max.Y; y++ {
		for x := legacyOverlayArea.Min.X; x < legacyOverlayArea.Max.X; x++ {
			if img.Pix[y*img.Stride+x*4+3] < 128 {
				return img
			}
		}
	}

	output := clone(img)

	for y := legacyOverlayArea.Min.Y; y < legacyOverlayArea.Max.Y; y++ {
		for x := legacyOverlayArea.Min.X; x < legacyOverlayArea.Max.X; x++ {
			output.Pix[y*output.Stride+x*4+3] = 0
		}
	}

	return output
}

func clone(img *image.NRGBA) *image.NRGBA {
	bounds := img.Bounds()
	output := image.NewNRGBA(bounds)

	draw.Draw(output, bounds, img, zeroPoint, draw.Src)

	return output
}

func getSlimOffset(slim bool) int {
	if slim {
		return 1
	}

	return 0
}

func composite(dst, src *image.NRGBA, dx, dy int) {
	outputBounds := dst.Bounds()
	srcBounds := src.Bounds()

	for x := srcBounds.Min.X; x < srcBounds.Max.X; x++ {
		for y := srcBounds.Min.Y; y < srcBounds.Max.Y; y++ {
			if dx+x < outputBounds.Min.X || dy+y < outputBounds.Min.Y || dx+x >= outputBounds.Max.X || dy+y >= outputBounds.Max.Y {
				continue
			}

			index := y*src.Stride + x*4
			sourceColor := src.Pix[index : index+4]

			index = (dy+y)*dst.Stride + (dx+x)*4
			outputColor := dst.Pix[index : index+4]

			compositeColors(outputColor, sourceColor)
		}
	}
}

// This function is a whole mess of code that I do not want to touch, but it
// seems to work very well. Most of this code was influenced by code in the
// `go/x/image` package, but with a lot less redundancy. The color mixing
// code was taken from the built-in Go method draw.Draw() from the
// `image/draw` package.
func compositeTransform(dst, src *image.NRGBA, m matrix2x2, outputX, outputY float64) {
	sourceBounds := src.Bounds()

	dstBounds := dst.Bounds()

	im := m.Inverse()
	dr := transformRect(m, src.Bounds())
	dox, doy := translateCoordinatesWithMatrix(outputX, outputY, m)

	for boundX := dr.Min.X; boundX < dr.Max.X; boundX++ {
		for boundY := dr.Min.Y; boundY < dr.Max.Y; boundY++ {
			outputX, outputY := boundX+int(dox), boundY+int(doy)

			if outputX < dstBounds.Min.X || outputY < dstBounds.Min.Y || outputX >= dstBounds.Max.X || outputY >= dstBounds.Max.Y {
				continue
			}

			sourceX, sourceY := translateCoordinatesWithMatrix(float64(boundX), float64(boundY), im)

			if int(sourceX) < sourceBounds.Min.X || int(sourceY) < sourceBounds.Min.Y || int(sourceX) >= sourceBounds.Max.X || int(sourceY) >= sourceBounds.Max.Y {
				continue
			}

			index := int(sourceY)*src.Stride + int(sourceX)*4
			sourceColor := src.Pix[index : index+4]

			index = outputY*dst.Stride + outputX*4
			outputColor := dst.Pix[index : index+4]

			compositeColors(outputColor, sourceColor)
		}
	}
}

// compositeColors draws the non-premultiplied source color over the non-premultiplied output color
// in place, using the Porter-Duff "over" operator.
func compositeColors(outputColor, sourceColor []uint8) {
	sourceAlpha := uint32(sourceColor[3])

	if sourceAlpha == 0 {
		return
	}

	if sourceAlpha == math.MaxUint8 {
		copy(outputColor[:4], sourceColor[:4])

		return
	}

	// All values below are scaled by 255 to stay in integer math
	destinationWeight := uint32(outputColor[3]) * (math.MaxUint8 - sourceAlpha)
	sourceWeight := sourceAlpha * math.MaxUint8
	totalWeight := sourceWeight + destinationWeight

	for i := 0; i < 3; i++ {
		outputColor[i] = uint8((uint32(sourceColor[i])*sourceWeight + uint32(outputColor[i])*destinationWeight + totalWeight/2) / totalWeight)
	}

	outputColor[3] = uint8((totalWeight + math.MaxUint8/2) / math.MaxUint8)
}

func rotate90(img *image.NRGBA) *image.NRGBA {
	bounds := img.Bounds().Size()
	output := image.NewNRGBA(image.Rect(0, 0, bounds.Y, bounds.X))

	for x := 0; x < bounds.X; x++ {
		for y := 0; y < bounds.Y; y++ {
			index := y*img.Stride + x*4
			inputColor := img.Pix[index : index+4]

			index = int(x)*output.Stride + int(y)*4 // Intentionally flipped X and Y
			output.Pix[index] = inputColor[0]
			output.Pix[index+1] = inputColor[1]
			output.Pix[index+2] = inputColor[2]
			output.Pix[index+3] = inputColor[3]
		}
	}

	return output
}

func rotate270(img *image.NRGBA) *image.NRGBA {
	bounds := img.Bounds().Size()
	output := image.NewNRGBA(image.Rect(0, 0, bounds.Y, bounds.X))

	for x := 0; x < bounds.X; x++ {
		for y := 0; y < bounds.Y; y++ {
			index := y*img.Stride + x*4
			inputColor := img.Pix[index : index+4]

			index = (bounds.X-int(x)-1)*output.Stride + int(y)*4 // Intentionally flipped X and Y
			output.Pix[index] = inputColor[0]
			output.Pix[index+1] = inputColor[1]
			output.Pix[index+2] = inputColor[2]
			output.Pix[index+3] = inputColor[3]
		}
	}

	return output
}

func squareAndCenter(img *image.NRGBA) *image.NRGBA {
	var (
		size    int = max(img.Rect.Size().X, img.Rect.Size().Y)
		offsetX int = int((float64(size) - float64(img.Rect.Size().X)) / 2)
		offsetY int = int((float64(size) - float64(img.Rect.Size().Y)) / 2)

		output *image.NRGBA = image.NewNRGBA(image.Rect(0, 0, size, size))
	)

	composite(output, img, offsetX, offsetY)

	return output
}

// isEven returns whether the hexadecimal digit has an even value, and false for the second value if the
// character is not a lower-case hexadecimal digit.
// Credit: https://github.com/LapisBlue/Lapitar/blob/55ede80ce4ebb5ecc2b968164afb40f61b4cc509/mc/uuid.go#L23
func isEven(c uint8) (bool, bool) {
	switch {
	case c >= '0' && c <= '9':
		return (c & 1) == 0, true
	case c >= 'a' && c <= 'f':
		return (c & 1) == 1, true
	default:
		return false, false
	}
}
