package gzip

const (
	minMatch   = 3
	maxMatch   = 258
	windowSize = 32768
	endOfBlock = 256
)

func (w *bitWriter) deflate(input []byte) {
	w.writeBits(1, 1) // BFINAL
	w.writeBits(1, 2) // BTYPE 01, fixed Huffman codes
	var recent positions
	for pos := 0; pos < len(input); {
		match := recent.find(input, pos)
		if match.length < minMatch {
			w.writeSymbol(int(input[pos]))
			pos++
			continue
		}
		w.writeMatch(match)
		pos += match.length
	}
	w.writeSymbol(endOfBlock)
}

type match struct {
	length   int
	distance int
}

// Keep one candidate per hash bucket. Collisions only affect compression ratio.
type positions [1 << hashBits]int

const hashBits = 12

func (p *positions) find(input []byte, pos int) match {
	if len(input)-pos < minMatch {
		return match{}
	}
	bucket := hash(input[pos:])
	previous := p[bucket] - 1
	p[bucket] = pos + 1 // Zero marks an unused bucket.
	if previous < 0 || pos-previous > windowSize {
		return match{}
	}
	length := commonPrefix(input[previous:], input[pos:])
	return match{length: length, distance: pos - previous}
}

func hash(b []byte) uint32 {
	key := uint32(b[0])<<16 | uint32(b[1])<<8 | uint32(b[2])
	const multiplier = 0x9e3779b1
	return (key * multiplier) >> (32 - hashBits)
}

func commonPrefix(a, b []byte) int {
	limit := min(len(b), maxMatch)
	for i := range limit {
		if a[i] != b[i] {
			return i
		}
	}
	return limit
}
