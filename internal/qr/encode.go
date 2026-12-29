// Package qr encodes tunnel URLs locally as byte-mode QR Codes (Model 2).
package qr

import "errors"

// ISO/IEC 18004 level L. Versions 1 through 10 cover HTTPS URLs with
// a DNS hostname of up to 253 bytes and an optional port.
type layout struct {
	data, blocks, parity int // total payload codewords, block count, parity per block
}

var layouts = [...]layout{
	{}, // indexed by version
	{19, 1, 7}, {34, 1, 10}, {55, 1, 15}, {80, 1, 20}, {108, 1, 26},
	{136, 2, 18}, {156, 2, 20}, {194, 2, 24}, {232, 2, 30}, {274, 4, 18},
}

func encode(text string) ([][]bool, error) {
	for version := 1; version < len(layouts); version++ {
		spec := layouts[version]
		header := 2 // four mode bits, eight length bits and four terminator bits
		if version >= 10 {
			header++ // sixteen length bits
		}
		if len(text)+header > spec.data {
			continue
		}

		data := make([]byte, spec.data)
		data[0] = 0x40 // byte mode
		if header == 3 {
			data[0] |= byte(len(text) >> 12)
			data[1] = byte(len(text) >> 4)
		} else {
			data[0] |= byte(len(text) >> 4)
		}
		data[header-1] = byte(len(text) << 4)
		for i := 0; i < len(text); i++ {
			data[header-1+i] |= text[i] >> 4
			data[header+i] = text[i] << 4
		}
		for i, pad := header+len(text), byte(0xec); i < len(data); i++ {
			data[i] = pad
			pad ^= 0xec ^ 0x11
		}
		return matrix(version, spec.interleave(data)), nil
	}
	return nil, errors.New("link too long for a terminal QR code")
}

func (s layout) interleave(data []byte) []byte {
	// The shorter data blocks precede any longer blocks. Parity stays separate.
	blocks := make([][]byte, s.blocks)
	checks := make([][]byte, s.blocks)
	for i := range blocks {
		count := len(data) / (s.blocks - i)
		blocks[i], data = data[:count], data[count:]
		checks[i] = parity(blocks[i], s.parity)
	}
	out := make([]byte, 0, s.data+s.blocks*s.parity)
	for _, group := range [][][]byte{blocks, checks} {
		for col := range len(group[len(group)-1]) {
			for _, block := range group {
				if col < len(block) {
					out = append(out, block[col])
				}
			}
		}
	}
	return out
}

// Reed-Solomon error correction over the QR field, with primitive polynomial 0x11d.
func multiply(x, y byte) byte {
	var product byte
	for y != 0 {
		if y&1 != 0 {
			product ^= x
		}
		high := x&0x80 != 0
		x <<= 1
		if high {
			x ^= 0x1d
		}
		y >>= 1
	}
	return product
}

func parity(data []byte, count int) []byte {
	// Multiply the generator polynomial by (x + 2^i) at each step.
	gen := []byte{1}
	root := byte(1)
	for range count {
		gen = append(gen, 0)
		for j := len(gen) - 1; j > 0; j-- {
			gen[j] ^= multiply(gen[j-1], root)
		}
		root = multiply(root, 2)
	}
	work := append([]byte(nil), data...)
	work = append(work, make([]byte, count)...)
	for i := range data {
		lead := work[i]
		for j, coefficient := range gen {
			work[i+j] ^= multiply(coefficient, lead)
		}
	}
	return work[len(data):]
}
