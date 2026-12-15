package skin

import (
	"encoding/binary"
	"image"
)

// downsample draws the image in src, of width*factor x height*factor pixels laid out as in image.NRGBA with rows
// stride bytes apart, onto the width x height area of dst from the point on. Every pixel of dst is the average of a
// factor x factor block of src, its colors weighted by their alpha.
func downsample(dst *image.NRGBA, at image.Point, src []uint8, stride, width, height, factor int) {
	samples := uint32(factor * factor)

	for y := range height {
		row := dst.Pix[dst.PixOffset(at.X, at.Y+y):]

		for x := range width {
			var r, g, b, a uint32

			for sampleY := y * factor; sampleY < (y+1)*factor; sampleY++ {
				block := src[sampleY*stride+x*factor*4 : sampleY*stride+(x+1)*factor*4]

				for i := 0; i < len(block); i += 4 {
					alpha := uint32(block[i+3])

					r += uint32(block[i]) * alpha
					g += uint32(block[i+1]) * alpha
					b += uint32(block[i+2]) * alpha
					a += alpha
				}
			}

			if a == 0 {
				continue
			}

			binary.LittleEndian.PutUint32(row[x*4:], packChannels((r+a/2)/a, (g+a/2)/a, (b+a/2)/a, (a+samples/2)/samples))
		}
	}
}
