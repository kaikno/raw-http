package gzip

import "math/bits"

type bitWriter struct {
	data    []byte
	pending uint32
	count   int
}

func (w *bitWriter) writeBits(value, width int) {
	w.pending |= uint32(value) << w.count
	w.count += width
	for w.count >= 8 {
		w.data = append(w.data, byte(w.pending))
		w.pending >>= 8
		w.count -= 8
	}
}

func (w *bitWriter) finish() []byte {
	if w.count > 0 {
		return append(w.data, byte(w.pending))
	}
	return w.data
}

// Only Huffman codes travel most significant bit first (RFC 1951 §3.1.1).
func (w *bitWriter) writeCode(code, width int) {
	reversed := bits.Reverse16(uint16(code)) >> (16 - width)
	w.writeBits(int(reversed), width)
}

// Fixed literal/length alphabet from RFC 1951 §3.2.6.
func (w *bitWriter) writeSymbol(symbol int) {
	switch {
	case symbol <= 143:
		w.writeCode(0x30+symbol, 8)
	case symbol <= 255:
		w.writeCode(0x190+symbol-144, 9)
	case symbol <= 279:
		w.writeCode(symbol-256, 7)
	default:
		w.writeCode(0xc0+symbol-280, 8)
	}
}

func (w *bitWriter) writeMatch(m match) {
	length, l := lengthCodes.lookup(m.length)
	w.writeSymbol(257 + length)
	w.writeBits(m.length-l.base, l.extra)

	distance, d := distanceCodes.lookup(m.distance)
	w.writeCode(distance, 5)
	w.writeBits(m.distance-d.base, d.extra)
}

type codeRange struct {
	base  int
	extra int
}

type alphabet []codeRange

func (a alphabet) lookup(value int) (int, codeRange) {
	index := len(a) - 1
	for value < a[index].base {
		index--
	}
	return index, a[index]
}

// Bases and extra bit counts from RFC 1951 §3.2.5.
var lengthCodes = alphabet{
	{3, 0}, {4, 0}, {5, 0}, {6, 0}, {7, 0}, {8, 0}, {9, 0}, {10, 0},
	{11, 1}, {13, 1}, {15, 1}, {17, 1}, {19, 2}, {23, 2}, {27, 2}, {31, 2},
	{35, 3}, {43, 3}, {51, 3}, {59, 3}, {67, 4}, {83, 4}, {99, 4}, {115, 4},
	{131, 5}, {163, 5}, {195, 5}, {227, 5}, {258, 0},
}

var distanceCodes = alphabet{
	{1, 0}, {2, 0}, {3, 0}, {4, 0}, {5, 1}, {7, 1}, {9, 2}, {13, 2},
	{17, 3}, {25, 3}, {33, 4}, {49, 4}, {65, 5}, {97, 5}, {129, 6}, {193, 6},
	{257, 7}, {385, 7}, {513, 8}, {769, 8}, {1025, 9}, {1537, 9}, {2049, 10}, {3073, 10},
	{4097, 11}, {6145, 11}, {8193, 12}, {12289, 12}, {16385, 13}, {24577, 13},
}
