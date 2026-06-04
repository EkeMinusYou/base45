package base45

import (
	"bytes"
	"testing"
)

// Test vectors from RFC 9285 section 4.3 and Appendix A.
var rfcVectors = []struct {
	decoded string
	encoded string
}{
	{"AB", "BB8"},
	{"Hello!!", "%69 VD92EX0"},
	{"base-45", "UJCLQE7W581"},
	{"ietf!", "QED8WEX0"},
	{"", ""},
}

func TestEncode(t *testing.T) {
	for _, v := range rfcVectors {
		got := EncodeToString([]byte(v.decoded))
		if got != v.encoded {
			t.Errorf("EncodeToString(%q) = %q, want %q", v.decoded, got, v.encoded)
		}
	}
}

func TestDecode(t *testing.T) {
	for _, v := range rfcVectors {
		got, err := DecodeString(v.encoded)
		if err != nil {
			t.Errorf("DecodeString(%q) error: %v", v.encoded, err)
			continue
		}
		if !bytes.Equal(got, []byte(v.decoded)) {
			t.Errorf("DecodeString(%q) = %q, want %q", v.encoded, got, v.decoded)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	for i := range 256 {
		// All single bytes.
		src := []byte{byte(i)}
		enc := EncodeToString(src)
		dec, err := DecodeString(enc)
		if err != nil {
			t.Fatalf("decode %q: %v", enc, err)
		}
		if !bytes.Equal(src, dec) {
			t.Fatalf("roundtrip %x -> %q -> %x", src, enc, dec)
		}
	}
	// A longer arbitrary buffer.
	src := make([]byte, 1024)
	for i := range src {
		src[i] = byte(i * 7)
	}
	enc := EncodeToString(src)
	dec, err := DecodeString(enc)
	if err != nil {
		t.Fatalf("decode long: %v", err)
	}
	if !bytes.Equal(src, dec) {
		t.Fatalf("long roundtrip mismatch")
	}
}

func TestDecodeErrors(t *testing.T) {
	cases := []struct {
		name string
		in   string
	}{
		{"invalid char", "A!B"},
		{"value out of range triple", ":::"}, // 44 + 44*45 + 44*2025 = 91124 > 0xFFFF
		{"value out of range pair", "::"},    // 44 + 44*45 = 2024 > 0xFF
		{"bad length", "A"},                  // remainder of 1 char is invalid
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := DecodeString(c.in)
			if err == nil {
				t.Errorf("expected error for %q, got nil", c.in)
			}
		})
	}
}

func TestEncodedDecodedLen(t *testing.T) {
	cases := []struct {
		in, encoded, decoded int
	}{
		{0, 0, 0},
		{1, 2, 0},
		{2, 3, 1},
		{3, 5, 2},
		{4, 6, 2},
		{5, 8, 3},
	}
	for _, c := range cases {
		if got := EncodedLen(c.in); got != c.encoded {
			t.Errorf("EncodedLen(%d) = %d, want %d", c.in, got, c.encoded)
		}
		if got := DecodedLen(c.encoded); got != c.in {
			t.Errorf("DecodedLen(%d) = %d, want %d", c.encoded, got, c.in)
		}
	}
}
