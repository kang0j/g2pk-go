// Package g2pk provides Korean grapheme-to-phoneme conversion.
package g2pk

import (
	"strings"
	"unicode/utf8"
)

// Hangul Unicode ranges
const (
	HangulBase    = 0xAC00 // '가'
	HangulEnd     = 0xD7A3 // '힣'
	ChoseongBase  = 0x1100 // 'ᄀ'
	JungseongBase = 0x1161 // 'ᅡ'
	JongseongBase = 0x11A7 // jongseong filler (no jongseong)

	NumChoseong  = 19
	NumJungseong = 21
	NumJongseong = 28 // including no jongseong (0)
)

// Choseong (initial consonants) - 19 total
var Choseong = []rune{
	'ᄀ', 'ᄁ', 'ᄂ', 'ᄃ', 'ᄄ', 'ᄅ', 'ᄆ', 'ᄇ', 'ᄈ', 'ᄉ',
	'ᄊ', 'ᄋ', 'ᄌ', 'ᄍ', 'ᄎ', 'ᄏ', 'ᄐ', 'ᄑ', 'ᄒ',
}

// Jungseong (vowels) - 21 total
var Jungseong = []rune{
	'ᅡ', 'ᅢ', 'ᅣ', 'ᅤ', 'ᅥ', 'ᅦ', 'ᅧ', 'ᅨ', 'ᅩ', 'ᅪ',
	'ᅫ', 'ᅬ', 'ᅭ', 'ᅮ', 'ᅯ', 'ᅰ', 'ᅱ', 'ᅲ', 'ᅳ', 'ᅴ', 'ᅵ',
}

// Jongseong (final consonants) - 28 total (index 0 = no jongseong)
var Jongseong = []rune{
	0, // no jongseong
	'ᆨ', 'ᆩ', 'ᆪ', 'ᆫ', 'ᆬ', 'ᆭ', 'ᆮ', 'ᆯ', 'ᆰ', 'ᆱ',
	'ᆲ', 'ᆳ', 'ᆴ', 'ᆵ', 'ᆶ', 'ᆷ', 'ᆸ', 'ᆹ', 'ᆺ', 'ᆻ',
	'ᆼ', 'ᆽ', 'ᆾ', 'ᆿ', 'ᇀ', 'ᇁ', 'ᇂ',
}

// IsHangulSyllable checks if a rune is a composed Hangul syllable (가-힣)
func IsHangulSyllable(r rune) bool {
	return r >= HangulBase && r <= HangulEnd
}

// IsChoseong checks if a rune is a Hangul choseong (ᄀ-ᄒ, U+1100-U+1112)
func IsChoseong(r rune) bool {
	return r >= 0x1100 && r <= 0x1112
}

// IsJungseong checks if a rune is a Hangul jungseong (ᅡ-ᅵ, U+1161-U+1175)
func IsJungseong(r rune) bool {
	return r >= 0x1161 && r <= 0x1175
}

// IsJongseong checks if a rune is a Hangul jongseong (ᆨ-ᇂ, U+11A8-U+11C2)
func IsJongseong(r rune) bool {
	return r >= 0x11A8 && r <= 0x11C2
}

// DecomposeHangul decomposes a Hangul syllable into choseong, jungseong, jongseong
// Returns (0, 0, 0) if not a valid Hangul syllable
func DecomposeHangul(r rune) (cho, jung, jong rune) {
	if !IsHangulSyllable(r) {
		return 0, 0, 0
	}

	code := r - HangulBase
	jongIdx := code % NumJongseong
	code /= NumJongseong
	jungIdx := code % NumJungseong
	choIdx := code / NumJungseong

	cho = Choseong[choIdx]
	jung = Jungseong[jungIdx]
	if jongIdx > 0 {
		jong = Jongseong[jongIdx]
	}
	return
}

// ComposeHangul composes choseong, jungseong, jongseong into a Hangul syllable
// jong can be 0 for no final consonant
func ComposeHangul(cho, jung, jong rune) rune {
	choIdx := -1
	for i, c := range Choseong {
		if c == cho {
			choIdx = i
			break
		}
	}
	if choIdx < 0 {
		return 0
	}

	jungIdx := -1
	for i, j := range Jungseong {
		if j == jung {
			jungIdx = i
			break
		}
	}
	if jungIdx < 0 {
		return 0
	}

	jongIdx := 0
	if jong != 0 {
		for i, j := range Jongseong {
			if j == jong {
				jongIdx = i
				break
			}
		}
	}

	return HangulBase + rune(choIdx*NumJungseong*NumJongseong+jungIdx*NumJongseong+jongIdx)
}

// H2J converts Hangul syllables to jamo (decomposed form)
// Similar to Python jamo.h2j()
func H2J(s string) string {
	var result strings.Builder
	result.Grow(len(s) * 3) // pre-allocate

	for _, r := range s {
		if IsHangulSyllable(r) {
			cho, jung, jong := DecomposeHangul(r)
			result.WriteRune(cho)
			result.WriteRune(jung)
			if jong != 0 {
				result.WriteRune(jong)
			}
		} else {
			result.WriteRune(r)
		}
	}
	return result.String()
}

// J2H composes jamo characters into a Hangul syllable
// Takes 2 or 3 runes: choseong, jungseong, and optional jongseong
func J2H(cho, jung rune, jong ...rune) rune {
	var jongVal rune
	if len(jong) > 0 {
		jongVal = jong[0]
	}
	return ComposeHangul(cho, jung, jongVal)
}

// J2HString composes a jamo string (cho+jung or cho+jung+jong) into a syllable string
func J2HString(s string) string {
	runes := []rune(s)
	if len(runes) < 2 {
		return s
	}
	if len(runes) == 2 {
		return string(J2H(runes[0], runes[1]))
	}
	return string(J2H(runes[0], runes[1], runes[2]))
}

// GetJamoLength returns the number of jamo in a Hangul string
func GetJamoLength(s string) int {
	count := 0
	for _, r := range s {
		if IsHangulSyllable(r) {
			_, _, jong := DecomposeHangul(r)
			if jong != 0 {
				count += 3
			} else {
				count += 2
			}
		} else {
			count++
		}
	}
	return count
}

// RuneCount returns the number of runes in a string
func RuneCount(s string) int {
	return utf8.RuneCountInString(s)
}
