package main

// Downsample premultiplied color and coverage together. A 1:3:3:1
// tent filter reduces shimmer without blurring the interior of a texel.
var rows [4][480]uint64

func resolve(dst []uint32) {
	n := N / 2
	// The four-tap filter does not visit the outer rim. Always overwrite
	// it on the reused Windows surface, including after green-screen mode.
	for x := 0; x < n; x++ {
		dst[x] = pix[x*2]
		dst[(n-1)*n+x] = pix[(N-1)*N+x*2]
		dst[x*n] = pix[2*x*N]
		dst[x*n+n-1] = pix[2*x*N+N-1]
	}
	for y := 0; y < N; y++ {
		row := &rows[y%4]
		for x := 1; x < n-1; x++ {
			var sum uint64
			for j := -1; j < 3; j++ {
				i := y*N + x*2 + j
				c := pix[i]
				a := uint64(c >> 24)
				p := uint64(c&0xff) | uint64(c&0xff00)<<8 | uint64(c&0xff0000)<<16 | a<<48
				if j == 0 || j == 1 {
					p *= 3
				}
				sum += p
			}
			row[x] = sum
		}
		if y >= 4 && y%2 == 0 {
			out := (y/2 - 1) * n
			for x := 1; x < n-1; x++ {
				v := rows[(y-3)%4][x] + 3*(rows[(y-2)%4][x]+rows[(y-1)%4][x]) + rows[y%4][x] + 0x0020002000200020
				v >>= 6
				dst[out+x] = uint32(v&255 | (v>>8)&0xff00 | (v>>16)&0xff0000 | (v>>24)&0xff000000)
			}
		}
	}
}
