# g2pk-go

Korean Grapheme-to-Phoneme (G2P) conversion library for Go.

This is a Go port of the Python [g2pK](https://github.com/kyubyong/g2pK) library by Kyubyong Park.

## Features

- Convert Korean text to phonetic representation based on Korean Standard Pronunciation rules
- Support for MeCab morphological analysis (optional, requires CGO)
- English to Hangul conversion using CMU Pronouncing Dictionary (optional)
- Number to Korean spelling conversion
- Customizable pronunciation options (descriptive/prescriptive)

## Installation

```bash
go get github.com/kang0j/g2pk-go
```

### MeCab Setup (Optional but Recommended)

For full functionality, install MeCab with Korean dictionary:

```bash
# macOS
brew install mecab mecab-ko mecab-ko-dic

# Ubuntu/Debian
sudo apt-get install mecab libmecab-dev
# Then install mecab-ko-dic separately
```

## Usage

### Basic Usage (without MeCab)

```go
package main

import (
    "fmt"
    "github.com/kang0j/g2pk-go"
)

func main() {
    g2p := g2pk.NewSimple()

    result := g2p.ConvertSimple("학교에 갔다")
    fmt.Println(result) // 학꾜에 갇따
}
```

### With MeCab

```go
package main

import (
    "fmt"
    "github.com/kang0j/g2pk-go"
)

func main() {
    mecab, err := g2pk.NewMeCab("/path/to/mecab-ko-dic")
    if err != nil {
        panic(err)
    }
    defer mecab.Close()

    g2p, _ := g2pk.New(mecab, "")

    result := g2p.ConvertSimple("3개를 먹었다")
    fmt.Println(result) // 세개를 머걷따
}
```

### With Options

```go
opts := g2pk.Options{
    Descriptive: true,  // Use colloquial pronunciation
    Verbose:     false, // Print conversion process
    GroupVowels: false, // Normalize vowels
    ToSyl:       true,  // Output as syllables (not jamo)
}

result := g2p.Convert("나의 친구", opts)
```

## CLI Tool

Build and use the command-line tool:

```bash
# Build
CGO_CFLAGS="-I/opt/homebrew/include" \
CGO_LDFLAGS="-L/opt/homebrew/lib -lmecab" \
go build -o g2pk ./cmd/g2pk

# Usage
./g2pk '학교에 갔다'
# Output: 학꾜에 갇따

# With MeCab
./g2pk -mecab /opt/homebrew/opt/mecab-ko-dic/lib/mecab/dic/mecab-ko-dic '3개를'
# Output: 세개를

# Options
./g2pk -d '나의 친구'  # Descriptive pronunciation
./g2pk -v '학교'       # Verbose mode
./g2pk -g '개폐'       # Group vowels
./g2pk -j '한글'       # Output jamo instead of syllables
```

## API Reference

### Types

```go
type G2p struct { ... }

type Options struct {
    Descriptive bool  // Colloquial vs standard pronunciation
    Verbose     bool  // Show conversion details
    GroupVowels bool  // Normalize similar vowels
    ToSyl       bool  // Compose jamo into syllables
}

type MeCabInterface interface {
    Pos(text string) []Token
}
```

### Functions

- `NewSimple() *G2p` - Create G2p without MeCab/CMU dict
- `New(mecab MeCabInterface, cmuPath string) (*G2p, error)` - Create G2p with optional MeCab and CMU dict
- `(g *G2p) Convert(text string, opts Options) string` - Convert text with options
- `(g *G2p) ConvertSimple(text string) string` - Convert with default options
- `NewMeCab(dicDir string) (*MeCab, error)` - Create MeCab instance

## License

Apache License 2.0 (same as original g2pK)

## Credits

- Original Python library: [g2pK](https://github.com/kyubyong/g2pK) by Kyubyong Park
- Go MeCab binding: [go-mecab](https://github.com/shogo82148/go-mecab)
- Ported to Go using [Claude Code](https://claude.ai/claude-code)
