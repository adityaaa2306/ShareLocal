package qr

func grid(size int) [][]bool {
	rows := make([][]bool, size)
	for y := range rows {
		rows[y] = make([]bool, size)
	}
	return rows
}

func matrix(version int, words []byte) [][]bool {
	n := 17 + 4*version
	dark, reserved := grid(n), grid(n)
	mark := func(x, y int, value bool) {
		dark[y][x], reserved[y][x] = value, true
	}

	// Timing lines and the three finder patterns with their white separators.
	for i := range n {
		mark(6, i, i%2 == 0)
		mark(i, 6, i%2 == 0)
	}
	for _, center := range [][2]int{{3, 3}, {n - 4, 3}, {3, n - 4}} {
		for dy := -4; dy <= 4; dy++ {
			for dx := -4; dx <= 4; dx++ {
				x, y := center[0]+dx, center[1]+dy
				if x >= 0 && y >= 0 && x < n && y < n {
					d := max(dx, -dx, dy, -dy)
					mark(x, y, d == 3 || d <= 1)
				}
			}
		}
	}
	if version > 1 {
		centers := []int{6, n - 7}
		if version >= 7 {
			centers = []int{6, n / 2, n - 7}
		}
		for _, x := range centers {
			for _, y := range centers {
				if (x == 6 && y != n/2) || (y == 6 && x == n-7) {
					continue // overlaps a finder
				}
				for dy := -2; dy <= 2; dy++ {
					for dx := -2; dx <= 2; dx++ {
						mark(x+dx, y+dy, max(dx, -dx, dy, -dy) != 1)
					}
				}
			}
		}
	}
	if version >= 7 {
		// Version information with a twelve-bit BCH remainder.
		bits := version << 12
		for i := 17; i >= 12; i-- {
			if bits&(1<<i) != 0 {
				bits ^= 0x1f25 << (i - 12)
			}
		}
		bits |= version << 12
		for i := range 18 {
			x, y := n-11+i%3, i/3
			mark(x, y, bits&(1<<i) != 0)
			mark(y, x, bits&(1<<i) != 0)
		}
	}

	// Both copies of the level L, mask 0 format word, skipping timing lines.
	const format = 0x77c4
	for i := range 15 {
		value := format&(1<<i) != 0
		if i <= 7 {
			y := i
			if y >= 6 {
				y++
			}
			mark(8, y, value)
			mark(n-1-i, 8, value)
		} else {
			x := 14 - i
			if i == 8 {
				x = 7
			}
			mark(x, 8, value)
			mark(8, n-15+i, value)
		}
	}
	mark(8, n-8, true)

	// Write alternating two-column stripes from the bottom right, MSB first.
	index, up := 0, true
	for right := n - 1; right > 0; right -= 2 {
		if right == 6 {
			right--
		}
		for row := range n {
			y := row
			if up {
				y = n - 1 - row
			}
			for x := right; x >= right-1; x-- {
				if reserved[y][x] {
					continue
				}
				bit := index/8 < len(words) && words[index/8]&(0x80>>(index%8)) != 0
				dark[y][x] = bit != ((x+y)%2 == 0)
				index++
			}
		}
		up = !up
	}
	return dark
}
