package skin

import "encoding/binary"

const (
	// depthTolerance is how much farther from the camera a side may be than the side already drawn at a pixel and
	// still be drawn over it. It lets the overlay of a flat view, which lies on the base layer, be drawn over it
	// rather than alternating with it through rounding errors.
	depthTolerance float32 = 1e-3
	// fixedShift is the number of fractional bits of the fixed-point texture coordinates stepped along a row of a
	// side seen without perspective
	fixedShift int = 32
)

// canvas is an image the sides of the player model are drawn onto. It keeps how near to the camera the side drawn
// at every pixel is, so that a side is hidden by any side in front of it whatever order they are drawn in.
type canvas struct {
	// pix holds the pixels in the layout of image.NRGBA, from the top left pixel of the canvas, with rows stride bytes
	// apart
	pix    []uint8
	stride int
	width  int
	height int
	// depth is the nearness to the camera of the side drawn at every pixel, see camera.Nearness(), or 0 where no side
	// was drawn
	depth []float32
	// silhouettes are the pixels the base layer of each part covers on every row, at part*height+row, whether hidden
	// or not, which hide the inside of the part's overlay
	silhouettes []span
	// texture is the texture of the skin drawn on the sides
	texture *texture
	// perspective is whether the sides are projected with perspective, which makes their texture coordinates step
	// unevenly along a row of pixels
	perspective bool
}

// Draw draws the face onto the canvas.
func (c *canvas) Draw(f *face) {
	var (
		minX   int     = max(f.minX, 0)
		maxX   int     = min(f.maxX, c.width)
		minY   int     = max(f.minY, 0)
		maxY   int     = min(f.maxY, c.height)
		width  float64 = float64(f.width)
		height float64 = float64(f.height)
	)

	for y := minY; y < maxY && minX < maxX; y++ {
		var (
			centerX float64 = float64(minX) + 0.5
			centerY float64 = float64(y) + 0.5
			u       float64 = f.u.At(centerX, centerY)
			v       float64 = f.v.At(centerX, centerY)
			w       float64 = f.w.At(centerX, centerY)
			from    int     = 0
			to      int     = maxX - minX
		)

		// Only the pixels whose centers are on the side are drawn: those where u/w is within [0, width] and v/w within
		// [0, height], w being positive
		from, to = clip(u, f.u.X, from, to)
		from, to = clip(width*w-u, width*f.w.X-f.u.X, from, to)
		from, to = clip(v, f.v.X, from, to)
		from, to = clip(height*w-v, height*f.w.X-f.v.X, from, to)

		if from >= to {
			continue
		}

		silhouette := &c.silhouettes[f.part*c.height+y]

		switch f.layer {
		case baseLayer:
			// The sides of the base layer of a part together cover its silhouette
			silhouette.from = min(silhouette.from, minX+from)
			silhouette.to = max(silhouette.to, minX+to)
		case insideLayer:
			// The base layer is inside the overlay, so it hides the inside of the overlay wherever it covers the canvas,
			// which leaves only the rim of the overlay around it to draw
			if !silhouette.Empty() {
				c.drawRow(f, y, minX, from, min(to, silhouette.from-minX), u, v, w)
				from = max(from, silhouette.to-minX)
			}
		}

		c.drawRow(f, y, minX, from, to, u, v, w)
	}
}

// drawRow draws the pixels from minX+from up to minX+to of the row of the face, whose texture coordinates are u/w and
// v/w at the center of the pixel at minX.
func (c *canvas) drawRow(f *face, y, minX, from, to int, u, v, w float64) {
	if from >= to {
		return
	}

	var (
		first  int       = minX + from
		depths []float32 = c.depth[y*c.width+first : y*c.width+minX+to]
		pixels []uint8   = c.pix[y*c.stride+first*4:]
		skip   float64   = float64(from)
		z      float64   = f.depth.At(float64(first)+0.5, float64(y)+0.5)
	)

	if c.perspective {
		c.drawPerspective(f, depths, pixels, u+f.u.X*skip, v+f.v.X*skip, w+f.w.X*skip, z)
	} else {
		c.drawOrthographic(f, depths, pixels, u+f.u.X*skip, v+f.v.X*skip, z)
	}
}

// drawOrthographic draws a row of the face seen without perspective onto the pixels, whose depths are given, starting
// with the texture coordinates u and v and the depth z. Its texture coordinates step by the same amount at every
// pixel, which is added in fixed point to save converting them to integers.
//
// Drawing a texel is written out here and in drawPerspective() rather than in a function, which the compiler would
// not inline and whose call would take as long as the rest of the loop.
func (c *canvas) drawOrthographic(f *face, depths []float32, pixels []uint8, u, v, z float64) {
	var (
		texels     *texture = c.texture
		first      int      = f.texture
		brightness uint32   = f.brightness
		fixedU     int64    = toFixed(u)
		fixedV     int64    = toFixed(v)
		stepU      int64    = toFixed(f.u.X)
		stepV      int64    = toFixed(f.v.X)
		stepZ      float64  = f.depth.X
		lastU      int      = f.width - 1
		lastV      int      = f.height - 1
	)

	for i := range depths {
		near := float32(z)

		if near+depthTolerance >= depths[i] {
			var (
				texelU int    = min(max(int(fixedU>>fixedShift), 0), lastU)
				texelV int    = min(max(int(fixedV>>fixedShift), 0), lastV)
				texel  uint32 = texels[(first+texelV*textureSize+texelU)&(len(texels)-1)]
			)

			// Transparent texels are skipped, and translucent ones blended over the pixel
			if texel >= 1<<24 {
				pixel := pixels[i*4 : i*4+4 : i*4+4]

				if brightness != fullBrightness {
					texel = shade(texel, brightness)
				}

				if texel < 0xff<<24 {
					texel = blend(binary.LittleEndian.Uint32(pixel), texel)
				}

				binary.LittleEndian.PutUint32(pixel, texel)
				depths[i] = near
			}
		}

		fixedU += stepU
		fixedV += stepV
		z += stepZ
	}
}

// drawPerspective draws a row of the face seen with perspective onto the pixels, whose depths are given, starting with
// the texture coordinates u/w and v/w and the depth z.
func (c *canvas) drawPerspective(f *face, depths []float32, pixels []uint8, u, v, w, z float64) {
	var (
		texels     *texture = c.texture
		first      int      = f.texture
		brightness uint32   = f.brightness
		stepU      float64  = f.u.X
		stepV      float64  = f.v.X
		stepW      float64  = f.w.X
		stepZ      float64  = f.depth.X
		lastU      int      = f.width - 1
		lastV      int      = f.height - 1
	)

	for i := range depths {
		near := float32(z)

		if near+depthTolerance >= depths[i] {
			var (
				inverse float64 = 1 / w
				texelU  int     = min(max(int(u*inverse), 0), lastU)
				texelV  int     = min(max(int(v*inverse), 0), lastV)
				texel   uint32  = texels[(first+texelV*textureSize+texelU)&(len(texels)-1)]
			)

			// Transparent texels are skipped, and translucent ones blended over the pixel
			if texel >= 1<<24 {
				pixel := pixels[i*4 : i*4+4 : i*4+4]

				if brightness != fullBrightness {
					texel = shade(texel, brightness)
				}

				if texel < 0xff<<24 {
					texel = blend(binary.LittleEndian.Uint32(pixel), texel)
				}

				binary.LittleEndian.PutUint32(pixel, texel)
				depths[i] = near
			}
		}

		u += stepU
		v += stepV
		w += stepW
		z += stepZ
	}
}

// toFixed returns the number in fixed point, with fixedShift fractional bits.
func toFixed(value float64) int64 {
	return int64(value * (1 << fixedShift))
}
