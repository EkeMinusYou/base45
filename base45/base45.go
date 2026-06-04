// Package base45 implements base45 encoding as specified by RFC 9285.
package base45

import "fmt"

// Alphabet is the base45 alphabet defined in RFC 9285.
const Alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ $%*+-./:"

var decodeMap [256]int8

func init() {
	for i := range decodeMap {
		decodeMap[i] = -1
	}
	for i := range len(Alphabet) {
		decodeMap[Alphabet[i]] = int8(i)
	}
}

// EncodedLen returns the length in bytes of the base45 encoding of an input
// buffer of length n.
func EncodedLen(n int) int {
	return (n/2)*3 + (n%2)*2
}

// DecodedLen returns the maximum length in bytes of the decoded data
// corresponding to n bytes of base45-encoded data. A base45 input of length n
// must satisfy n%3 != 1.
func DecodedLen(n int) int {
	return (n/3)*2 + (n%3)/2
}

// IsValid reports whether b is part of the base45 alphabet.
func IsValid(b byte) bool {
	return decodeMap[b] >= 0
}

// Encode writes the base45 encoding of src to dst. dst must be at least
// EncodedLen(len(src)) bytes long. Encode returns the number of bytes written.
func Encode(dst, src []byte) int {
	di := 0
	si := 0
	for ; si+2 <= len(src); si += 2 {
		n := uint(src[si])<<8 | uint(src[si+1])
		dst[di] = Alphabet[n%45]
		dst[di+1] = Alphabet[(n/45)%45]
		dst[di+2] = Alphabet[n/2025]
		di += 3
	}
	if si < len(src) {
		n := uint(src[si])
		dst[di] = Alphabet[n%45]
		dst[di+1] = Alphabet[n/45]
		di += 2
	}
	return di
}

// EncodeToString returns the base45 encoding of src.
func EncodeToString(src []byte) string {
	buf := make([]byte, EncodedLen(len(src)))
	Encode(buf, src)
	return string(buf)
}

// Decode decodes the base45-encoded data in src and writes the result to dst.
// dst must be at least DecodedLen(len(src)) bytes long. Decode returns the
// number of bytes written and any error encountered.
func Decode(dst, src []byte) (int, error) {
	di := 0
	si := 0
	for ; si+3 <= len(src); si += 3 {
		a := decodeMap[src[si]]
		b := decodeMap[src[si+1]]
		c := decodeMap[src[si+2]]
		if a < 0 {
			return di, fmt.Errorf("base45: invalid character %q at offset %d", src[si], si)
		}
		if b < 0 {
			return di, fmt.Errorf("base45: invalid character %q at offset %d", src[si+1], si+1)
		}
		if c < 0 {
			return di, fmt.Errorf("base45: invalid character %q at offset %d", src[si+2], si+2)
		}
		n := uint(a) + uint(b)*45 + uint(c)*2025
		if n > 0xFFFF {
			return di, fmt.Errorf("base45: value out of range at offset %d", si)
		}
		dst[di] = byte(n >> 8)
		dst[di+1] = byte(n)
		di += 2
	}
	switch len(src) - si {
	case 0:
		return di, nil
	case 2:
		a := decodeMap[src[si]]
		b := decodeMap[src[si+1]]
		if a < 0 {
			return di, fmt.Errorf("base45: invalid character %q at offset %d", src[si], si)
		}
		if b < 0 {
			return di, fmt.Errorf("base45: invalid character %q at offset %d", src[si+1], si+1)
		}
		n := uint(a) + uint(b)*45
		if n > 0xFF {
			return di, fmt.Errorf("base45: value out of range at offset %d", si)
		}
		dst[di] = byte(n)
		di++
		return di, nil
	default:
		return di, fmt.Errorf("base45: invalid input length (must not have %d trailing character)", len(src)-si)
	}
}

// DecodeString returns the bytes represented by the base45 string s.
func DecodeString(s string) ([]byte, error) {
	src := []byte(s)
	dst := make([]byte, DecodedLen(len(src)))
	n, err := Decode(dst, src)
	if err != nil {
		return nil, err
	}
	return dst[:n], nil
}
