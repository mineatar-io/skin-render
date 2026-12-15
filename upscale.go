package skin

import (
	"encoding/binary"
	"image"
)

// upscale draws every pixel of the width x height image in src, laid out as in image.NRGBA with rows stride bytes
// apart, as a factor x factor square of dst, from the point on.
func upscale(dst *image.NRGBA, at image.Point, src []uint8, stride, width, height, factor int) {
	length := width * factor * 4

	for y := range height {
		var (
			offset int     = dst.PixOffset(at.X, at.Y+y*factor)
			row    []uint8 = dst.Pix[offset : offset+length]
		)

		for x := range width {
			color := binary.LittleEndian.Uint32(src[y*stride+x*4:])

			for i := x * factor; i < (x+1)*factor; i++ {
				binary.LittleEndian.PutUint32(row[i*4:], color)
			}
		}

		for i := 1; i < factor; i++ {
			offset := dst.PixOffset(at.X, at.Y+y*factor+i)

			copy(dst.Pix[offset:offset+length], row)
		}
	}
}
