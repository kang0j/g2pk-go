package g2pk

import (
	"strings"

	"github.com/shogo82148/go-mecab"
)

// MeCab wraps the go-mecab library for Korean morphological analysis
type MeCab struct {
	tagger mecab.MeCab
}

// NewMeCab creates a new MeCab instance
// dicDir is the path to the MeCab dictionary directory (e.g., mecab-ko-dic)
// If dicDir is empty, it uses the default dictionary path
func NewMeCab(dicDir string) (*MeCab, error) {
	args := map[string]string{}
	if dicDir != "" {
		args["dicdir"] = dicDir
	}

	tagger, err := mecab.New(args)
	if err != nil {
		return nil, err
	}

	return &MeCab{tagger: tagger}, nil
}

// Pos performs part-of-speech tagging on the input text
// Returns a slice of Token structs with surface form and POS tag
func (m *MeCab) Pos(text string) []Token {
	if m == nil {
		return nil
	}

	result, err := m.tagger.Parse(text)
	if err != nil {
		return nil
	}

	var tokens []Token
	lines := strings.Split(result, "\n")

	for _, line := range lines {
		if line == "EOS" || line == "" {
			continue
		}

		// Format: surface\tPOS,detail1,detail2,...
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) < 2 {
			continue
		}

		surface := parts[0]
		features := strings.Split(parts[1], ",")
		pos := ""
		if len(features) > 0 {
			pos = features[0]
		}

		tokens = append(tokens, Token{
			Surface: surface,
			POS:     pos,
		})
	}

	return tokens
}

// Close releases the MeCab resources
func (m *MeCab) Close() {
	if m != nil {
		m.tagger.Destroy()
	}
}
