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
