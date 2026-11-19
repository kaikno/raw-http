package gzip

const endOfBlock = 256

func (w *bitWriter) deflate(input []byte) {
	w.writeBits(1, 1) // BFINAL
	w.writeBits(1, 2) // BTYPE 01, fixed Huffman codes
	for _, b := range input {
		w.writeSymbol(int(b))
	}
	w.writeSymbol(endOfBlock)
}
