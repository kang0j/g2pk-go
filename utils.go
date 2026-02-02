package g2pk

import (
	"bufio"
	"embed"
	"fmt"
	"regexp"
	"strings"
)

//go:embed data/table.csv
var tableCSV string

//go:embed data/rules.txt
var rulesTxt string

//go:embed data/idioms.txt
var idiomsTxt string

// TableEntry represents a single entry in the pronunciation rule table
type TableEntry struct {
	Pattern     string
	Replacement string
	RuleIDs     []string
}

// convertBackreferences converts Python regex backreferences (\1, \2, etc.) to Go format (${1}, ${2}, etc.)
func convertBackreferences(s string) string {
	re := regexp.MustCompile(`\\(\d)`)
	return re.ReplaceAllString(s, "${$1}")
}

// ParseTable parses the main rule table from embedded CSV
func ParseTable() []TableEntry {
	var table []TableEntry
	lines := strings.Split(tableCSV, "\n")
	if len(lines) < 2 {
		return table
	}

	// Remove BOM if present
	if strings.HasPrefix(lines[0], "\ufeff") {
		lines[0] = strings.TrimPrefix(lines[0], "\ufeff")
	}

	onsets := strings.Split(lines[0], ",")

	for _, line := range lines[1:] {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		cols := strings.Split(line, ",")
		if len(cols) == 0 {
			continue
		}
		coda := cols[0]

		for i, onset := range onsets {
			if i == 0 || i >= len(cols) {
				continue
			}
			cell := cols[i]
			if len(cell) == 0 {
				continue
			}

			pattern := coda + onset
			var replacement string
			var ruleIDs []string

			if strings.Contains(cell, "(") {
				parts := strings.Split(cell, "(")
				replacement = parts[0]
				if len(parts) > 1 {
					ruleIDStr := strings.TrimSuffix(parts[1], ")")
					ruleIDs = strings.Split(ruleIDStr, "/")
				}
			} else {
				replacement = cell
			}

			// Convert Python regex backreference \1 to Go format ${1}
			replacement = convertBackreferences(replacement)

			table = append(table, TableEntry{
				Pattern:     pattern,
				Replacement: replacement,
				RuleIDs:     ruleIDs,
			})
		}
	}
	return table
}

// GetRuleID2Text returns a map of rule ID to rule text
func GetRuleID2Text() map[string]string {
	ruleID2Text := make(map[string]string)

	rules := strings.Split(strings.TrimSpace(rulesTxt), "\n\n")
	for _, rule := range rules {
		lines := strings.Split(rule, "\n")
		if len(lines) < 1 {
			continue
		}
		ruleID := strings.TrimSpace(lines[0])
		if len(lines) > 1 {
			ruleID2Text[ruleID] = strings.Join(lines[1:], "\n")
		} else {
			ruleID2Text[ruleID] = ""
		}
	}
	return ruleID2Text
}

// LoadIdioms loads idiom replacements from embedded file
func LoadIdioms() [][2]string {
	var idioms [][2]string

	scanner := bufio.NewScanner(strings.NewReader(idiomsTxt))
	for scanner.Scan() {
		line := scanner.Text()
		// Remove comments
		if idx := strings.Index(line, "#"); idx >= 0 {
			line = line[:idx]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.Contains(line, "===") {
			parts := strings.Split(line, "===")
			if len(parts) == 2 {
				idioms = append(idioms, [2]string{parts[0], parts[1]})
			}
		}
	}
	return idioms
}

// Annotate attaches POS tags to the given string using MeCab
func Annotate(s string, mecab MeCabInterface) string {
	if mecab == nil {
		return s
	}

	tokens := mecab.Pos(s)
	if tokens == nil {
		return s
	}

	// Verify tokenization matches input
	var tokenStr strings.Builder
	for _, token := range tokens {
		tokenStr.WriteString(token.Surface)
	}
	if strings.ReplaceAll(s, " ", "") != tokenStr.String() {
		return s
	}

	// Find blank positions (rune index, not byte index)
	var blanks []int
	sRunes := []rune(s)
	for i, char := range sRunes {
		if char == ' ' {
			blanks = append(blanks, i)
		}
	}

	// Build tag sequence
	var tagSeq strings.Builder
	for _, token := range tokens {
		tag := token.POS
		// Get last POS if compound
		if idx := strings.LastIndex(tag, "+"); idx >= 0 {
			tag = tag[idx+1:]
		}

		if tag == "NNBC" { // bound noun
			tag = "B"
		} else if len(tag) > 0 {
			tag = string(tag[0])
		}

		// Add underscores for multi-char tokens
		tokenLen := len([]rune(token.Surface))
		for j := 0; j < tokenLen-1; j++ {
			tagSeq.WriteRune('_')
		}
		tagSeq.WriteString(tag)
	}

	tagSeqStr := tagSeq.String()

	// Re-insert blanks
	tagRunes := []rune(tagSeqStr)
	for _, i := range blanks {
		if i < len(tagRunes) {
			tagRunes = append(tagRunes[:i], append([]rune{' '}, tagRunes[i:]...)...)
		}
	}
	tagSeqStr = string(tagRunes)

	// Build annotated string
	var annotated strings.Builder
	tagRunes = []rune(tagSeqStr)

	for i, char := range sRunes {
		annotated.WriteRune(char)
		if i >= len(tagRunes) {
			continue
		}
		tag := tagRunes[i]

		if char == '의' && tag == 'J' {
			annotated.WriteString("/J")
		} else if tag == 'E' {
			jamo := H2J(string(char))
			jamoRunes := []rune(jamo)
			if len(jamoRunes) > 0 {
				lastJamo := jamoRunes[len(jamoRunes)-1]
				if lastJamo == 'ᆯ' {
					annotated.WriteString("/E")
				}
			}
		} else if tag == 'V' {
			jamo := H2J(string(char))
			jamoRunes := []rune(jamo)
			if len(jamoRunes) > 0 {
				lastJamo := jamoRunes[len(jamoRunes)-1]
				if strings.ContainsRune("ᆫᆬᆷᆱᆰᆲᆴ", lastJamo) {
					annotated.WriteString("/P")
				}
			}
		} else if tag == 'B' { // bound noun
			annotated.WriteString("/B")
		}
	}

	return annotated.String()
}

// Compose assembles jamo letters into Hangul syllables
func Compose(letters string) string {
	// Insert placeholder ᄋ before vowels without preceding choseong
	re := regexp.MustCompile(`(^|[^\x{1100}-\x{1112}])([\x{1161}-\x{1175}])`)
	letters = re.ReplaceAllString(letters, "${1}ᄋ${2}")

	result := letters

	// c+v+c pattern (choseong + jungseong + jongseong)
	reCVC := regexp.MustCompile(`[\x{1100}-\x{1112}][\x{1161}-\x{1175}][\x{11A8}-\x{11C2}]`)
	syls := reCVC.FindAllString(result, -1)
	seen := make(map[string]bool)
	for _, syl := range syls {
		if seen[syl] {
			continue
		}
		seen[syl] = true
		runes := []rune(syl)
		if len(runes) == 3 {
			composed := J2H(runes[0], runes[1], runes[2])
			if composed != 0 {
				result = strings.ReplaceAll(result, syl, string(composed))
			}
		}
	}

	// c+v pattern (choseong + jungseong)
	reCV := regexp.MustCompile(`[\x{1100}-\x{1112}][\x{1161}-\x{1175}]`)
	syls = reCV.FindAllString(result, -1)
	seen = make(map[string]bool)
	for _, syl := range syls {
		if seen[syl] {
			continue
		}
		seen[syl] = true
		runes := []rune(syl)
		if len(runes) == 2 {
			composed := J2H(runes[0], runes[1])
			if composed != 0 {
				result = strings.ReplaceAll(result, syl, string(composed))
			}
		}
	}

	return result
}

// Group normalizes vowels that contemporary speakers don't distinguish
func Group(inp string) string {
	replacements := [][2]string{
		{"ᅢ", "ᅦ"},
		{"ᅤ", "ᅨ"},
		{"ᅫ", "ᅬ"},
		{"ᅰ", "ᅬ"},
	}
	for _, r := range replacements {
		inp = strings.ReplaceAll(inp, r[0], r[1])
	}
	return inp
}

// Gloss displays the process and relevant information (for verbose mode)
func Gloss(verbose bool, out, inp, rule string) {
	if !verbose {
		return
	}

	// Remove annotation markers for comparison
	re := regexp.MustCompile(`/[EJPB]`)
	cleanInp := re.ReplaceAllString(inp, "")

	if out != inp && out != cleanInp {
		fmt.Println(Compose(inp), "->", Compose(out))
		fmt.Printf("\033[1;31m%s\033[0m\n", rule)
	}
}

// MeCabInterface defines the interface for MeCab morphological analyzer
type MeCabInterface interface {
	Pos(text string) []Token
}

// Token represents a morphological token
type Token struct {
	Surface string
	POS     string
}

// Embed provides access to embedded files
var Embed embed.FS
