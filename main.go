package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/EkeMinusYou/base45/base45"
)

func main() {
	err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	if err == nil {
		return
	}
	if err == flag.ErrHelp {
		return
	}
	fmt.Fprintln(os.Stderr, "base45:", err)
	os.Exit(1)
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("base45", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var (
		decode        bool
		wrap          int
		ignoreGarbage bool
	)
	fs.BoolVar(&decode, "d", false, "decode data")
	fs.BoolVar(&decode, "decode", false, "decode data")
	fs.IntVar(&wrap, "w", 76, "wrap encoded lines after COLS character (use 0 to disable)")
	fs.IntVar(&wrap, "wrap", 76, "wrap encoded lines after COLS character (use 0 to disable)")
	fs.BoolVar(&ignoreGarbage, "i", false, "when decoding, ignore non-alphabet characters")
	fs.BoolVar(&ignoreGarbage, "ignore-garbage", false, "when decoding, ignore non-alphabet characters")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: base45 [OPTION]... [FILE]")
		fmt.Fprintln(stderr, "Base45 encode or decode FILE, or standard input, to standard output.")
		fmt.Fprintln(stderr, "With no FILE, or when FILE is -, read standard input.")
		fmt.Fprintln(stderr)
		fmt.Fprintln(stderr, "  -d, --decode           decode data")
		fmt.Fprintln(stderr, "  -i, --ignore-garbage   when decoding, ignore non-alphabet characters")
		fmt.Fprintln(stderr, "  -w, --wrap=COLS        wrap encoded lines after COLS character (default 76).")
		fmt.Fprintln(stderr, "                         Use 0 to disable line wrapping")
		fmt.Fprintln(stderr, "      --help             display this help and exit")
	}

	if err := fs.Parse(args); err != nil {
		return err
	}
	if wrap < 0 {
		return fmt.Errorf("invalid wrap size: %d", wrap)
	}
	if fs.NArg() > 1 {
		return fmt.Errorf("extra operand %q", fs.Arg(1))
	}

	in := stdin
	if fs.NArg() == 1 && fs.Arg(0) != "-" {
		f, err := os.Open(fs.Arg(0))
		if err != nil {
			return err
		}
		defer f.Close()
		in = f
	}

	out := bufio.NewWriter(stdout)
	defer out.Flush()

	if decode {
		return decodeStream(out, in, ignoreGarbage)
	}
	return encodeStream(out, in, wrap)
}

func encodeStream(w io.Writer, r io.Reader, wrap int) error {
	lw := &lineWrapper{w: w, wrap: wrap}
	enc := base45.NewEncoder(lw)
	if _, err := io.Copy(enc, r); err != nil {
		return err
	}
	if err := enc.Close(); err != nil {
		return err
	}
	return lw.Close()
}

func decodeStream(w io.Writer, r io.Reader, ignoreGarbage bool) error {
	if ignoreGarbage {
		r = &garbageFilter{r: r}
	}
	dec := base45.NewDecoder(r)
	_, err := io.Copy(w, dec)
	return err
}

// lineWrapper inserts a newline into the stream after every `wrap` bytes. With
// wrap <= 0 the stream is passed through unchanged. Close emits a trailing
// newline iff any bytes were written and the stream is not already
// newline-terminated.
type lineWrapper struct {
	w    io.Writer
	wrap int
	col  int
}

func (lw *lineWrapper) Write(p []byte) (int, error) {
	if lw.wrap <= 0 {
		n, err := lw.w.Write(p)
		lw.col += n
		return n, err
	}
	written := 0
	for len(p) > 0 {
		room := min(lw.wrap-lw.col, len(p))
		n, err := lw.w.Write(p[:room])
		written += n
		lw.col += n
		if err != nil {
			return written, err
		}
		p = p[n:]
		if lw.col >= lw.wrap {
			if _, err := lw.w.Write([]byte{'\n'}); err != nil {
				return written, err
			}
			lw.col = 0
		}
	}
	return written, nil
}

func (lw *lineWrapper) Close() error {
	if lw.col == 0 {
		return nil
	}
	_, err := lw.w.Write([]byte{'\n'})
	lw.col = 0
	return err
}

// garbageFilter drops any byte that is neither part of the base45 alphabet nor
// a line separator (the decoder already strips those). It is used to implement
// --ignore-garbage.
type garbageFilter struct {
	r io.Reader
}

func (g *garbageFilter) Read(p []byte) (int, error) {
	for {
		n, err := g.r.Read(p)
		j := 0
		for i := range n {
			b := p[i]
			if base45.IsValid(b) || b == '\n' || b == '\r' || b == '\t' {
				p[j] = b
				j++
			}
		}
		if j > 0 || err != nil {
			return j, err
		}
		// Everything we got was garbage; loop to read more.
	}
}
