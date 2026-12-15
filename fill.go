package skin

import "encoding/binary"

// fill sets the pixels of the width x height area at the start of pix, laid out as in image.NRGBA with rows stride
// bytes apart, to the packed color.
func fill(pix []uint8, stride, width, height int, color uint32) {
	if width <= 0 || height <= 0 {
		return
	}

	row := pix[:width*4]

	for x := range width {
		binary.LittleEndian.PutUint32(row[x*4:], color)
	}

	for y := 1; y < height; y++ {
		copy(pix[y*stride:y*stride+len(row)], row)
	}
}
