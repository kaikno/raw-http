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
		"empty":               {},
		"one byte":            {255},
		"text":                []byte("hello, world"),
		"overlapping matches": bytes.Repeat([]byte("a"), 70000),
		"binary":              noise,
		"window boundary":     append(append([]byte("abc"), make([]byte, 32765)...), "abc"...),
	} {
		t.Run(name, func(t *testing.T) {
			checkRoundTrip(t, input)
		})
	}
}

func TestRepeatedTextShrinks(t *testing.T) {
	input := bytes.Repeat([]byte("the quick brown fox jumps over the lazy dog\n"), 1000)
	if size := len(encoder.Encode(input)); size >= len(input)/4 {
		t.Fatalf("compressed %d bytes to %d, expected at least 75%% savings", len(input), size)
	}
	checkRoundTrip(t, input)
}

func FuzzEncode(f *testing.F) {
	f.Add([]byte("abracadabra"))
	f.Add([]byte{0, 0, 0, 0, 0, 0})
	f.Fuzz(checkRoundTrip)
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
