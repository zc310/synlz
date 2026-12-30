# synlz

A pure Go decoder for the first SynLZ compression algorithm from
[Synopse mORMot](https://github.com/synopse/mORMot/blob/master/SynLZ.pas).
It uses only the Go standard library.

## Installation

```sh
go get github.com/zc310/synlz
```

## Usage

```go
import "github.com/zc310/synlz"

// compressed contains bytes produced by SynLZcompress1.
data, err := synlz.Decompress(compressed)
if err != nil {
    // Handle invalid or truncated compressed data.
}
```

`Decompress` supports the raw data format produced by `SynLZcompress1` and
returns `synlz.ErrInvalidData` for malformed or truncated input. It does not
decode the separate `SynLZcompress2` format or provide compression.

Compatibility has been checked against data produced by the Pascal and
assembly implementations of `SynLZcompress1`. The decoder is tested on 32-bit
and 64-bit Go.

## License

The decoder is adapted from Synopse SynLZ Compression, copyright Arnaud
Bouchez, Synopse Informatique. Following the original, it is available under
any of the following licenses:

- Mozilla Public License 1.1: [LICENSE.MPL-1.1](LICENSE.MPL-1.1)
- GNU General Public License 2.0 or later: [LICENSE.GPL-2.0](LICENSE.GPL-2.0)
- GNU Lesser General Public License 2.1 or later:
  [LICENSE.LGPL-2.1](LICENSE.LGPL-2.1)
