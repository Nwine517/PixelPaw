package main

// The renderer supplies premultiplied ARGB. Add only the missing share of
// the key color, keeping partially covered edges and particles smooth.
func flattenLive(dst, src []uint32, blue bool) {
	shift := uint(8)
	if blue {
		shift = 0
	}
	for i, c := range src {
		dst[i] = (c | 0xff000000) + ((255 - (c >> 24)) << shift)
	}
}
