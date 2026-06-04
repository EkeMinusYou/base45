package base45

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func makeSample(n int) []byte {
	src := make([]byte, n)
	for i := range src {
		src[i] = byte(i*13 + 7)
	}
	return src
}

func TestEncoderMatchesBatch(t *testing.T) {
	for _, n := range []int{0, 1, 2, 3, 4, 5, 100, 1023, 1024, 1025, 4096} {
		src := makeSample(n)
		want := EncodeToString(src)

		for _, chunk := range []int{1, 2, 3, 7, 64, 1024} {
			var buf bytes.Buffer
			enc := NewEncoder(&buf)
			for i := 0; i < len(src); i += chunk {
				end := min(i+chunk, len(src))
				if _, err := enc.Write(src[i:end]); err != nil {
					t.Fatalf("n=%d chunk=%d write: %v", n, chunk, err)
				}
			}
			if err := enc.Close(); err != nil {
				t.Fatalf("n=%d chunk=%d close: %v", n, chunk, err)
			}
			if got := buf.String(); got != want {
				t.Errorf("n=%d chunk=%d: got %q, want %q", n, chunk, got, want)
			}
		}
	}
}

func TestEncoderWriteAfterClose(t *testing.T) {
	enc := NewEncoder(io.Discard)
	if err := enc.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := enc.Write([]byte("x")); err == nil {
		t.Error("expected error writing after close")
	}
}

type chunkReader struct {
	data []byte
	size int
	pos  int
}

func (c *chunkReader) Read(p []byte) (int, error) {
	if c.pos >= len(c.data) {
		return 0, io.EOF
	}
	n := min(min(c.size, len(p)), len(c.data)-c.pos)
	copy(p, c.data[c.pos:c.pos+n])
	c.pos += n
	return n, nil
}

func TestDecoderRoundTrip(t *testing.T) {
	for _, n := range []int{0, 1, 2, 3, 4, 5, 100, 1023, 1024, 1025, 4096} {
		src := makeSample(n)
		encoded := EncodeToString(src)

		for _, chunk := range []int{1, 2, 3, 7, 64, 1024} {
			dec := NewDecoder(&chunkReader{data: []byte(encoded), size: chunk})
			got, err := io.ReadAll(dec)
			if err != nil {
				t.Fatalf("n=%d chunk=%d: %v", n, chunk, err)
			}
			if !bytes.Equal(got, src) {
				t.Errorf("n=%d chunk=%d mismatch", n, chunk)
			}
		}
	}
}

func TestDecoderIgnoresLineSeparators(t *testing.T) {
	src := []byte("Hello, base45 streaming world!")
	encoded := EncodeToString(src)
	// Sprinkle line separators between every character.
	var wrapped strings.Builder
	for i, c := range encoded {
		if i > 0 && i%4 == 0 {
			wrapped.WriteString("\r\n")
		}
		if i > 0 && i%7 == 0 {
			wrapped.WriteByte('\t')
		}
		wrapped.WriteRune(c)
	}

	dec := NewDecoder(strings.NewReader(wrapped.String()))
	got, err := io.ReadAll(dec)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, src) {
		t.Errorf("got %q, want %q", got, src)
	}
}

func TestDecoderInvalidTrailing(t *testing.T) {
	dec := NewDecoder(strings.NewReader("BB8A")) // 4 chars: one valid triple + 1 stray
	_, err := io.ReadAll(dec)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestDecoderPropagatesReaderError(t *testing.T) {
	want := errors.New("boom")
	dec := NewDecoder(&errReader{err: want})
	_, err := io.ReadAll(dec)
	if !errors.Is(err, want) {
		t.Errorf("got %v, want %v", err, want)
	}
}

type errReader struct{ err error }

func (e *errReader) Read(p []byte) (int, error) { return 0, e.err }
