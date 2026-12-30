package synlz

import (
	"bytes"
	"encoding/base64"
	"errors"
	"testing"
)

func TestDecompress(t *testing.T) {
	literal32 := make([]byte, 32)
	for i := range literal32 {
		literal32[i] = byte(i)
	}

	// Compressed with the original SynLZcompress1pas from SynLZ.pas.
	tests := []struct {
		name       string
		compressed string
		want       []byte
	}{
		{name: "empty", compressed: "AAA=", want: []byte{}},
		{name: "32 literals", compressed: "IAAAAAAAAAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8AAAAA", want: literal32},
		{name: "33 literals", compressed: "IQAAAAAAAAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8AAAAAIA==", want: append(bytes.Clone(literal32), 32)},
		{name: "short matches", compressed: "LwAAAAECeyJudW1iZXJzIjoiMTIzLSkQIiwiaXNzdWURgDIwMjYxMAAAAAA1In0=", want: []byte(`{"numbers":"123-123-123-123","issue":"2026105"}`)},
		{name: "overlapping and long matches", compressed: "DgGIAQAAYWJjcEVjZGVmIDBFcEUpYw==", want: []byte(string(bytes.Repeat([]byte("abc"), 40)) + string(bytes.Repeat([]byte("def"), 30)) + string(bytes.Repeat([]byte("abc"), 20)))},
		{name: "large header and multiple control words", compressed: "oIwBAAAA/P97Iml0ZW0iOiJhYmMxMjMifSyQTv8gOv8QgP9wRf8gEP9Q/v+QTv8gOv8QgP9wRf8gEP9Q/v+QTv8gOv//////EID/cEX/IBD/UP7/kE7/IDr/EID/cEX/IBD/UP7/kE7/IDr/EID/cEX/IBD/UP7/kE7/IDr/EID/cEX/IBD/UP7/kE7/IDr/EID/cEX/IBD/UP7/kE7/IDr/EID/cEX//////yAQ/1D+/5BO/yA6/xCA/3BF/yAQ/1D+/5BO/yA6/xCA/3BF/yAQ/1D+/5BO/yA6/xCA/3BF/yAQ/1D+/5BO/yA6/xCA/3BF/yAQ/1D+/5BO/yA6/xCA/3BF/yAQ/1D+//////+QTv8gOv8QgP9wRf8gEP9Q/v+QTv8gOv8QgP9wRf8gEP9Q/v+QTv8gOv8QgP9wRf8gEP9Q/v+QTv8gOv8QgP9wRf8gEP9Q/v+QTv8gOv8QgP9wRf8gEP9Q/v+QTv8gOv///z8AEID/cEX/IBD/UP7/kE7/IDr/EID/cEX/IBD/UP7/kE7/IDr/EID/cEX/IBD/UP7/kE7/IDr/EID/cEX/IBD/UP7ILA==", want: bytes.Repeat([]byte(`{"item":"abc123"},`), 2000)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			compressed, err := base64.StdEncoding.DecodeString(tt.compressed)
			if err != nil {
				t.Fatal(err)
			}
			got, err := Decompress(compressed)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, tt.want) {
				t.Fatalf("decoded data differs: got %d bytes, want %d", len(got), len(tt.want))
			}
		})
	}
}

func TestDecompressInvalid(t *testing.T) {
	tests := []struct {
		name       string
		compressed []byte
	}{
		{name: "missing header"},
		{name: "truncated extended header", compressed: []byte{0, 0x80}},
		{name: "impossible output length", compressed: []byte{0xff, 0xff, 0xff, 0xff}},
		{name: "truncated control word", compressed: []byte{1, 0, 0, 0}},
		{name: "truncated literal", compressed: []byte{1, 0, 0, 0, 0, 0}},
		{name: "truncated match", compressed: []byte{3, 0, 1, 0, 0, 0, 1}},
		{name: "truncated extended match", compressed: []byte{18, 0, 1, 0, 0, 0, 0, 0}},
		{name: "unset match", compressed: []byte{3, 0, 1, 0, 0, 0, 1, 0}},
		{name: "match exceeds output", compressed: []byte{5, 0, 8, 0, 0, 0, 'a', 'b', 'c', 0x70, 0x45, 99}},
		{name: "trailing data", compressed: []byte{1, 0, 0, 0, 0, 0, 'a', 'b'}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Decompress(tt.compressed); !errors.Is(err, ErrInvalidData) {
				t.Fatalf("got error %v, want %v", err, ErrInvalidData)
			}
		})
	}
}
