# base45

A Go implementation of the base45 encoding defined in [RFC 9285](https://www.rfc-editor.org/rfc/rfc9285). Ships with a `base64(1)`-like CLI and a library whose API mirrors the conventions of the standard `encoding/base64` package.

## Installation

```sh
go install github.com/EkeMinusYou/base45@latest
```

Library only:

```sh
go get github.com/EkeMinusYou/base45/base45
```

## CLI

```
Usage: base45 [OPTION]... [FILE]
Base45 encode or decode FILE, or standard input, to standard output.
With no FILE, or when FILE is -, read standard input.

  -d, --decode           decode data
  -i, --ignore-garbage   when decoding, ignore non-alphabet characters
  -w, --wrap=COLS        wrap encoded lines after COLS character (default 76).
                         Use 0 to disable line wrapping
      --help             display this help and exit
```

### Examples

```sh
$ printf 'ietf!' | base45
QED8WEX0

$ printf 'ietf!' | base45 | base45 -d
ietf!

# Disable line wrapping
$ printf 'Hello!!' | base45 -w 0
%69 VD92EX0

# Input and output are streamed, so large files do not need to fit in memory
$ base45 large.bin | base45 -d > restored.bin
```

Combined short flags (e.g. `-di`) are not supported; pass them separately as `-d -i`.

## Library

```go
import "github.com/EkeMinusYou/base45/base45"
```

### Batch API

```go
encoded := base45.EncodeToString([]byte("ietf!"))
// "QED8WEX0"

decoded, err := base45.DecodeString("QED8WEX0")
// []byte("ietf!"), nil
```

### Streaming API

`NewEncoder` and `NewDecoder` follow the same shape as `encoding/base64`. The encoder must be closed so that a possible trailing odd byte is flushed.

```go
// Encode
enc := base45.NewEncoder(os.Stdout)
io.Copy(enc, src)
enc.Close()

// Decode — line separators (\n, \r, \t) in the input are skipped automatically
dec := base45.NewDecoder(src)
io.Copy(os.Stdout, dec)
```

### Helpers

| Function | Purpose |
| --- | --- |
| `EncodedLen(n int) int` | Length of the base45 encoding of `n` bytes |
| `DecodedLen(n int) int` | Maximum length of the decoded output for `n` base45 characters |
| `IsValid(b byte) bool` | Reports whether `b` is part of the base45 alphabet |
| `Alphabet` | The base45 alphabet string from RFC 9285 |

## License

MIT License. See [LICENSE](./LICENSE) for details.
