// Package gzip encodes a single RFC 1952 member with fixed Huffman DEFLATE.
package gzip

import "encoding/binary"

// Encode returns a gzip stream containing the input, without a name or timestamp.
func Encode(input []byte) []byte {
	header := []byte{0x1f, 0x8b, 8, 0, 0, 0, 0, 0, 0, 255}
	w := bitWriter{data: header}
	w.deflate(input)
	data := binary.LittleEndian.AppendUint32(w.finish(), checksum(input))
	return binary.LittleEndian.AppendUint32(data, uint32(len(input)))
}

func checksum(input []byte) uint32 {
	const polynomial = 0xedb88320
	crc := ^uint32(0)
	for _, b := range input {
		crc ^= uint32(b)
		for range 8 {
			if crc&1 == 1 {
				crc = crc>>1 ^ polynomial
			} else {
				crc >>= 1
			}
		}
	}
	return ^crc
}
