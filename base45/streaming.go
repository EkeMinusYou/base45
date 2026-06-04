package base45

import (
	"errors"
	"fmt"
	"io"
)

const (
	encChunkSize = 1024
	decChunkSize = 3072
)

var errEncoderClosed = errors.New("base45: write after close")

// NewEncoder returns a new base45 stream encoder. Bytes written to the encoder
// are encoded and written to w. Because base45 encodes input two bytes at a
// time, callers must Close the encoder to flush a possible trailing odd byte.
func NewEncoder(w io.Writer) io.WriteCloser {
	return &encoder{w: w}
}

type encoder struct {
	w      io.Writer
	err    error
	closed bool
	buf    byte
	nbuf   int // 0 or 1
	out    [encChunkSize / 2 * 3]byte
}

func (e *encoder) Write(p []byte) (int, error) {
	if e.closed {
		return 0, errEncoderClosed
	}
	if e.err != nil {
		return 0, e.err
	}

	n := 0

	// Combine the buffered odd byte from a previous Write with the first
	// byte of p so we can emit a complete triple.
	if e.nbuf == 1 && len(p) > 0 {
		v := uint(e.buf)<<8 | uint(p[0])
		e.out[0] = Alphabet[v%45]
		e.out[1] = Alphabet[(v/45)%45]
		e.out[2] = Alphabet[v/2025]
		if _, err := e.w.Write(e.out[:3]); err != nil {
			e.err = err
			return n, err
		}
		e.nbuf = 0
		p = p[1:]
		n = 1
	}

	// Encode complete pairs in bounded chunks.
	for len(p) >= 2 {
		chunk := min(len(p), encChunkSize)
		chunk -= chunk % 2

		nOut := Encode(e.out[:], p[:chunk])
		if _, err := e.w.Write(e.out[:nOut]); err != nil {
			e.err = err
			return n, err
		}
		n += chunk
		p = p[chunk:]
	}

	// Stash a trailing odd byte until either the next Write or Close.
	if len(p) == 1 {
		e.buf = p[0]
		e.nbuf = 1
		n++
	}

	return n, nil
}

func (e *encoder) Close() error {
	if e.closed {
		return nil
	}
	e.closed = true
	if e.err != nil {
		return e.err
	}
	if e.nbuf == 1 {
		v := uint(e.buf)
		e.out[0] = Alphabet[v%45]
		e.out[1] = Alphabet[v/45]
		if _, err := e.w.Write(e.out[:2]); err != nil {
			e.err = err
			return err
		}
		e.nbuf = 0
	}
	return nil
}

// NewDecoder returns a new base45 stream decoder. Line separators (\n, \r, \t)
// in the input are ignored. Any other character outside the base45 alphabet is
// rejected with an error.
func NewDecoder(r io.Reader) io.Reader {
	return &decoder{r: r}
}

type decoder struct {
	r       io.Reader
	err     error // sticky terminal error
	readErr error // pending error from r.Read, surfaced after we drain
	inBuf   [decChunkSize]byte
	nIn     int
	outBuf  [decChunkSize / 3 * 2]byte
	out     []byte // unread portion of outBuf
}

func (d *decoder) Read(p []byte) (int, error) {
	// Drain anything we already decoded but haven't handed back yet.
	if len(d.out) > 0 {
		n := copy(p, d.out)
		d.out = d.out[n:]
		return n, nil
	}
	if d.err != nil {
		return 0, d.err
	}

	// Pull more characters until we have at least one full triple or EOF.
	for d.nIn < 3 && d.readErr == nil {
		nn, rerr := d.r.Read(d.inBuf[d.nIn:])
		// Compact whitespace out of the freshly-read range.
		src := d.nIn
		dst := d.nIn
		end := d.nIn + nn
		for src < end {
			b := d.inBuf[src]
			if b != '\n' && b != '\r' && b != '\t' {
				d.inBuf[dst] = b
				dst++
			}
			src++
		}
		d.nIn = dst
		d.readErr = rerr
	}

	if d.nIn == 0 {
		d.err = d.readErr
		return 0, d.err
	}

	// On the final read we must also consume any trailing pair (1 byte of
	// output); mid-stream, only consume whole triples.
	var toDecode int
	if d.readErr != nil {
		if d.nIn%3 == 1 {
			d.err = fmt.Errorf("base45: invalid trailing character")
			return 0, d.err
		}
		toDecode = d.nIn
	} else {
		toDecode = (d.nIn / 3) * 3
	}

	outN, err := Decode(d.outBuf[:], d.inBuf[:toDecode])
	if err != nil {
		d.err = err
		return 0, err
	}
	d.out = d.outBuf[:outN]

	// Shift unconsumed input to the start of the buffer.
	copy(d.inBuf[:], d.inBuf[toDecode:d.nIn])
	d.nIn -= toDecode

	n := copy(p, d.out)
	d.out = d.out[n:]

	if len(d.out) == 0 && d.nIn == 0 && d.readErr != nil {
		d.err = d.readErr
	}

	return n, nil
}
