// Package g2pk provides Korean Grapheme-to-Phoneme conversion.
// It converts Korean text to its phonetic representation based on
// Korean Standard Pronunciation rules.
//
// This is a Go port of the Python g2pK library by Kyubyong Park.
// https://github.com/kyubyong/g2pK
package g2pk

import (
	"regexp"
	"strings"
)

// G2p is the main structure for grapheme-to-phoneme conversion
type G2p struct {
	mecab      MeCabInterface
	table      []TableEntry
	cmu        CMUDict
	rule2text  map[string]string
	idioms     [][2]string
	hasMeCab   bool
	hasCMUDict bool
}

// Options contains configuration options for G2p conversion
type Options struct {
	// Descriptive returns descriptive (colloquial) pronunciation if true,
	// otherwise returns prescriptive (standard) pronunciation
	Descriptive bool

	// Verbose prints detailed conversion process if true
	Verbose bool

	// GroupVowels normalizes vowels that contemporary speakers don't distinguish
	// (e.g., ㅐ -> ㅔ, ㅒ -> ㅖ)
	GroupVowels bool

	// ToSyl assembles jamo letters into syllables if true (default behavior)
	// If false, returns decomposed jamo string
	ToSyl bool
}

// DefaultOptions returns the default conversion options
func DefaultOptions() Options {
	return Options{
		Descriptive: false,
		Verbose:     false,
		GroupVowels: false,
		ToSyl:       true,
	}
}

// New creates a new G2p instance
// mecab can be nil if MeCab is not available
// cmuDictPath can be empty if CMU dictionary is not needed
func New(mecab MeCabInterface, cmuDictPath string) (*G2p, error) {
	g := &G2p{
		mecab:     mecab,
		table:     ParseTable(),
		rule2text: GetRuleID2Text(),
		idioms:    LoadIdioms(),
		hasMeCab:  mecab != nil,
	}

	if cmuDictPath != "" {
		cmu, err := LoadCMUDict(cmuDictPath)
		if err != nil {
			return nil, err
		}
		g.cmu = cmu
		g.hasCMUDict = true
	}

	return g, nil
}

// NewSimple creates a new G2p instance without MeCab or CMU dictionary
func NewSimple() *G2p {
	return &G2p{
		table:     ParseTable(),
		rule2text: GetRuleID2Text(),
		idioms:    LoadIdioms(),
	}
}

// SetMeCab sets the MeCab analyzer
func (g *G2p) SetMeCab(mecab MeCabInterface) {
	g.mecab = mecab
	g.hasMeCab = mecab != nil
}

// SetCMUDict sets the CMU dictionary
func (g *G2p) SetCMUDict(cmu CMUDict) {
	g.cmu = cmu
	g.hasCMUDict = cmu != nil
}

// Convert converts Korean text to its phonetic representation
func (g *G2p) Convert(text string, opts Options) string {
	// Step 1: Process idioms
	text = g.processIdioms(text, opts.Descriptive, opts.Verbose)

	// Step 2: Convert English to Hangul
	if g.hasCMUDict {
		text = ConvertEng(text, g.cmu)
	}

	// Step 3: Annotate with MeCab (POS tagging)
	if g.hasMeCab {
		text = Annotate(text, g.mecab)
	}

	// Step 4: Spell out Arabic numbers
	text = ConvertNum(text)

	// Step 5: Decompose Hangul to jamo
	inp := H2J(text)

	// Step 6: Apply special rules
	inp = ApplySpecialRules(inp, opts.Descriptive, opts.Verbose)

	// Remove annotation markers
	re := regexp.MustCompile(`/[PJEB]`)
	inp = re.ReplaceAllString(inp, "")

	// Step 7: Apply regular table rules (batchim + onset)
	for _, entry := range g.table {
		prevInp := inp
		entryRe := regexp.MustCompile(entry.Pattern)
		inp = entryRe.ReplaceAllString(inp, entry.Replacement)

		if opts.Verbose && len(entry.RuleIDs) > 0 {
			var rules []string
			for _, ruleID := range entry.RuleIDs {
				if ruleText, ok := g.rule2text[ruleID]; ok {
					rules = append(rules, ruleText)
				}
			}
			rule := strings.Join(rules, "\n")
			Gloss(opts.Verbose, inp, prevInp, rule)
		}
	}

	// Step 8: Apply linking rules
	inp = ApplyLinkingRules(inp, opts.Descriptive, opts.Verbose)

	// Step 9: Post-processing
	if opts.GroupVowels {
		inp = Group(inp)
	}

	if opts.ToSyl {
		inp = Compose(inp)
	}

	return inp
}

// ConvertSimple converts text using default options
func (g *G2p) ConvertSimple(text string) string {
	return g.Convert(text, DefaultOptions())
}

// processIdioms applies idiom replacements
func (g *G2p) processIdioms(text string, descriptive, verbose bool) string {
	rule := "from idioms.txt"
	out := text

	for _, idiom := range g.idioms {
		re := regexp.MustCompile(idiom[0])
		out = re.ReplaceAllString(out, idiom[1])
	}

	Gloss(verbose, out, text, rule)
	return out
}

// HasMeCab returns true if MeCab is available
func (g *G2p) HasMeCab() bool {
	return g.hasMeCab
}

// HasCMUDict returns true if CMU dictionary is loaded
func (g *G2p) HasCMUDict() bool {
	return g.hasCMUDict
}
