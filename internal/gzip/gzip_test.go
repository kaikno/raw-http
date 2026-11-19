package gzip_test

import (
	"bytes"
	"compress/gzip"
	"io"
	"math/rand"
	"testing"

	encoder "github.com/kaikno/raw-http/internal/gzip"
)

func TestEncode(t *testing.T) {
	noise := make([]byte, 128<<10)
	rand.New(rand.NewSource(42)).Read(noise)

	for name, input := range map[string][]byte{
		"empty":    {},
		"one byte": {255},
		"text":     []byte("hello, world"),
		"binary":   noise,
	} {
		t.Run(name, func(t *testing.T) {
			checkRoundTrip(t, input)
		})
	}
}

func checkRoundTrip(t *testing.T, input []byte) {
	t.Helper()
	reader, err := gzip.NewReader(bytes.NewReader(encoder.Encode(input)))
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, input) {
		t.Fatalf("decoded bytes differ from input (got %d bytes, want %d)", len(got), len(input))
	}
}
