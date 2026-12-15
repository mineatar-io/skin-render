package skin

import (
	"image"
	"math"
)

const (
	// depthTolerance is how much farther away a surface may be than the one already drawn at a pixel and still be
	// drawn over it. Without it, overlapping coplanar surfaces, such as the overlays of the torso and an arm, would
	// alternate between each other through rounding errors, rather than the one drawn last being shown.
	depthTolerance float32 = 1e-3
)

var (
	// isometricXScale is the horizontal distance on the image covered by one skin pixel along the X or Z axis. Both
	// also cover half a skin pixel vertically, while the Y axis points straight down
	isometricXScale float64 = math.Sqrt(3) / 2
)

// isometricCanvas draws cuboids of the player model onto an image, viewed isometrically from above, in front of and
// to the right of the player. It stores the depth of the nearest surface drawn at every pixel, so that a surface is
// hidden by any surface in front of it no matter the order they are drawn in, like it is in-game.
type isometricCanvas struct {
	// Image is the image the cuboids are drawn onto
	Image *image.NRGBA
	// depth is how far away the nearest surface drawn at each pixel of the image is, see depthOf()
	depth []float32
	// scale is the size of a skin pixel on the image
	scale float64
	// left and top are the projected position of the top left corner of the image, in skin pixels
	left float64
	top  float64
}

// newIsometricCanvas returns a canvas with an image just large enough to fit all bounds at the scale.
func newIsometricCanvas(scale int, bounds []cuboid) *isometricCanvas {
	var (
		left   float64 = math.Inf(1)
		top    float64 = math.Inf(1)
		right  float64 = math.Inf(-1)
		bottom float64 = math.Inf(-1)
	)

	for _, c := range bounds {
		// X and Z both point right on the image, Z and Y point down and X points up, see project()
		cuboidLeft, _ := project(c.Min)
		cuboidRight, _ := project(c.Max)
		_, cuboidTop := project(vector3{c.Max.X, c.Min.Y, c.Min.Z})
		_, cuboidBottom := project(vector3{c.Min.X, c.Max.Y, c.Max.Z})

		left = min(left, cuboidLeft)
		top = min(top, cuboidTop)
		right = max(right, cuboidRight)
		bottom = max(bottom, cuboidBottom)
	}

	var (
		width  int       = int(math.Ceil((right - left) * float64(scale)))
		height int       = int(math.Ceil((bottom - top) * float64(scale)))
		depth  []float32 = make([]float32, width*height)
	)

	for i := range depth {
		depth[i] = math.MaxFloat32
	}

	return &isometricCanvas{
		Image: image.NewNRGBA(image.Rect(0, 0, width, height)),
		depth: depth,
		scale: float64(scale),
		left:  left,
		top:   top,
	}
}

// DrawCuboid draws the sides of the cuboid that have a texture. The back, left and bottom sides face away from the
// viewer, so they can only be seen from the inside, through transparent pixels of an overlay.
func (c *isometricCanvas) DrawCuboid(box cuboid, textures cuboidTextures) {
	size := vector3{box.Max.X - box.Min.X, box.Max.Y - box.Min.Y, box.Max.Z - box.Min.Z}

	// The sides facing away are drawn first, so that translucent pixels of the sides facing the viewer blend over them
	c.drawSide(textures.Back, vector3{box.Max.X, box.Min.Y, box.Min.Z}, vector3{-size.X, 0, 0}, vector3{0, size.Y, 0})
	c.drawSide(textures.Left, vector3{box.Max.X, box.Min.Y, box.Max.Z}, vector3{0, 0, -size.Z}, vector3{0, size.Y, 0})
	c.drawSide(textures.Bottom, vector3{box.Min.X, box.Max.Y, box.Min.Z}, vector3{size.X, 0, 0}, vector3{0, 0, size.Z})
	c.drawSide(textures.Front, vector3{box.Min.X, box.Min.Y, box.Max.Z}, vector3{size.X, 0, 0}, vector3{0, size.Y, 0})
	c.drawSide(textures.Right, box.Min, vector3{0, 0, size.Z}, vector3{0, size.Y, 0})
	c.drawSide(textures.Top, box.Min, vector3{size.X, 0, 0}, vector3{0, 0, size.Z})
}

// drawSide draws the texture onto the side of a cuboid starting at the corner, with the width of the texture
// stretched along widthEdge and its height along heightEdge. A nil or fully transparent texture is skipped, which
// saves going over every pixel of the many overlay sides that skins leave empty.
func (c *isometricCanvas) drawSide(texture *image.NRGBA, corner, widthEdge, heightEdge vector3) {
	if texture == nil || isTransparent(texture) {
		return
	}

	var (
		textureWidth  float64 = float64(texture.Rect.Dx())
		textureHeight float64 = float64(texture.Rect.Dy())
		imageWidth    int     = c.Image.Rect.Dx()
	)

	cornerX, cornerY := c.imagePosition(corner)
	widthEndX, widthEndY := c.imagePosition(corner.Add(widthEdge))
	heightEndX, heightEndY := c.imagePosition(corner.Add(heightEdge))

	var (
		// uX, uY and vX, vY are the distance on the image from one texel to the next along the width and the height
		// of the texture, and farX, farY the position of the corner opposite to the starting one
		uX      float64 = (widthEndX - cornerX) / textureWidth
		uY      float64 = (widthEndY - cornerY) / textureWidth
		vX      float64 = (heightEndX - cornerX) / textureHeight
		vY      float64 = (heightEndY - cornerY) / textureHeight
		farX    float64 = widthEndX + heightEndX - cornerX
		farY    float64 = widthEndY + heightEndY - cornerY
		minX    int     = max(int(math.Floor(min(cornerX, widthEndX, heightEndX, farX))), 0)
		minY    int     = max(int(math.Floor(min(cornerY, widthEndY, heightEndY, farY))), 0)
		maxX    int     = min(int(math.Ceil(max(cornerX, widthEndX, heightEndX, farX))), imageWidth)
		maxY    int     = min(int(math.Ceil(max(cornerY, widthEndY, heightEndY, farY))), c.Image.Rect.Dy())
		inverse float64 = 1 / (uX*vY - vX*uY)
		stepU   float64 = vY * inverse
		stepV   float64 = -uY * inverse
		depth   float64 = depthOf(corner)
		depthU  float64 = depthOf(widthEdge) / textureWidth
		depthV  float64 = depthOf(heightEdge) / textureHeight
	)

	for y := minY; y < maxY; y++ {
		// Invert the mapping of texels onto the image to find the texel under the center of the first pixel of the
		// row, which moves by stepU and stepV with every pixel to the right
		offsetX, offsetY := float64(minX)+0.5-cornerX, float64(y)+0.5-cornerY
		rowU := (offsetX*vY - offsetY*vX) * inverse
		rowV := (offsetY*uX - offsetX*uY) * inverse

		// Only go over the pixels of the row that are on the side, which the bounds check below still guards
		fromU, toU := solveRange(rowU, stepU, textureWidth)
		fromV, toV := solveRange(rowV, stepV, textureHeight)
		from := max(fromU, fromV, 0)
		to := min(toU, toV, float64(maxX-minX))

		if from >= to {
			continue
		}

		for x := minX + int(from); x < minX+int(math.Ceil(to)); x++ {
			texelU := rowU + float64(x-minX)*stepU
			texelV := rowV + float64(x-minX)*stepV

			if texelU < 0 || texelV < 0 || texelU >= textureWidth || texelV >= textureHeight {
				continue
			}

			index := int(texelV)*texture.Stride + int(texelU)*4
			texel := texture.Pix[index : index+4]

			if texel[3] == 0 {
				continue
			}

			index = y*imageWidth + x
			distance := float32(depth + texelU*depthU + texelV*depthV)

			if distance > c.depth[index]+depthTolerance {
				continue
			}

			c.depth[index] = distance

			index = y*c.Image.Stride + x*4
			compositeColors(c.Image.Pix[index:index+4], texel)
		}
	}
}

// imagePosition returns the position of the point of the player model on the image.
func (c *isometricCanvas) imagePosition(point vector3) (float64, float64) {
	x, y := project(point)

	return (x - c.left) * c.scale, (y - c.top) * c.scale
}

// solveRange returns the range of t for which start + t*step lies within [0, limit). The range is empty when from is
// greater than to.
func solveRange(start, step, limit float64) (from float64, to float64) {
	switch {
	case step > 0:
		return -start / step, (limit - start) / step
	case step < 0:
		return (limit - start) / step, -start / step
	case start >= 0 && start < limit:
		return math.Inf(-1), math.Inf(1)
	default:
		return math.Inf(1), math.Inf(-1)
	}
}

// project returns the isometric projection of the point of the player model, in skin pixels.
func project(point vector3) (float64, float64) {
	return (point.X + point.Z) * isometricXScale, point.Y + (point.Z-point.X)/2
}

// depthOf returns how far the point of the player model is from the viewer, which looks at the player from above,
// in front and to the right. Only the order of the values is meaningful.
func depthOf(point vector3) float64 {
	return point.X + point.Y - point.Z
}
