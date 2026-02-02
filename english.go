package g2pk

import (
	"bufio"
	"os"
	"regexp"
	"strings"
)

// CMUDict represents the CMU Pronouncing Dictionary
type CMUDict map[string][]string

// LoadCMUDict loads the CMU dictionary from a file
// The file should be in the standard CMUdict format
func LoadCMUDict(path string) (CMUDict, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	dict := make(CMUDict)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		// Skip comments
		if strings.HasPrefix(line, ";;;") {
			continue
		}

		// Format: WORD  PH1 PH2 PH3...
		// or: WORD(1)  PH1 PH2 PH3...
		parts := strings.SplitN(line, "  ", 2)
		if len(parts) != 2 {
			continue
		}

		word := strings.ToLower(parts[0])
		// Remove variant number like (1), (2)
		if idx := strings.Index(word, "("); idx >= 0 {
			word = word[:idx]
		}

		phonemes := strings.Fields(parts[1])

		// Only keep first pronunciation
		if _, exists := dict[word]; !exists {
			dict[word] = phonemes
		}
	}

	return dict, scanner.Err()
}

// adjust modifies arpabets to fit our processes
func adjust(arpabets []string) []string {
	s := " " + strings.Join(arpabets, " ") + " $"

	// Remove stress markers (digits)
	re := regexp.MustCompile(`\d`)
	s = re.ReplaceAllString(s, "")

	s = strings.ReplaceAll(s, " T S ", " TS ")
	s = strings.ReplaceAll(s, " D Z ", " DZ ")
	s = strings.ReplaceAll(s, " AW ER ", " AWER ")
	s = strings.ReplaceAll(s, " IH R $", " IH ER ")
	s = strings.ReplaceAll(s, " EH R $", " EH ER ")
	s = strings.ReplaceAll(s, " $", "")

	return strings.Fields(strings.Trim(s, "$ "))
}

// toChoseong converts ARPABET to Korean choseong (onset)
func toChoseong(arpabet string) string {
	m := map[string]string{
		"B": "ᄇ", "CH": "ᄎ", "D": "ᄃ", "DH": "ᄃ", "DZ": "ᄌ",
		"F": "ᄑ", "G": "ᄀ", "HH": "ᄒ", "JH": "ᄌ", "K": "ᄏ",
		"L": "ᄅ", "M": "ᄆ", "N": "ᄂ", "NG": "ᄋ", "P": "ᄑ",
		"R": "ᄅ", "S": "ᄉ", "SH": "ᄉ", "T": "ᄐ", "TH": "ᄉ",
		"TS": "ᄎ", "V": "ᄇ", "W": "W", "Y": "Y", "Z": "ᄌ", "ZH": "ᄌ",
	}
	if v, ok := m[arpabet]; ok {
		return v
	}
	return arpabet
}

// toJungseong converts ARPABET to Korean jungseong (vowel)
func toJungseong(arpabet string) string {
	m := map[string]string{
		"AA": "ᅡ", "AE": "ᅢ", "AH": "ᅥ", "AO": "ᅩ",
		"AW": "ᅡ우", "AWER": "ᅡ워", "AY": "ᅡ이",
		"EH": "ᅦ", "ER": "ᅥ", "EY": "ᅦ이",
		"IH": "ᅵ", "IY": "ᅵ", "OW": "ᅩ", "OY": "ᅩ이",
		"UH": "ᅮ", "UW": "ᅮ",
	}
	if v, ok := m[arpabet]; ok {
		return v
	}
	return arpabet
}

// toJongseong converts ARPABET to Korean jongseong (coda)
func toJongseong(arpabet string) string {
	m := map[string]string{
		"B": "ᆸ", "CH": "ᆾ", "D": "ᆮ", "DH": "ᆮ", "F": "ᇁ",
		"G": "ᆨ", "HH": "ᇂ", "JH": "ᆽ", "K": "ᆨ", "L": "ᆯ",
		"M": "ᆷ", "N": "ᆫ", "NG": "ᆼ", "P": "ᆸ", "R": "ᆯ",
		"S": "ᆺ", "SH": "ᆺ", "T": "ᆺ", "TH": "ᆺ", "V": "ᆸ",
		"W": "ᆼ", "Y": "ᆼ", "Z": "ᆽ", "ZH": "ᆽ",
	}
	if v, ok := m[arpabet]; ok {
		return v
	}
	return arpabet
}

// reconstruct applies post-processing rules
func reconstruct(s string) string {
	pairs := [][2]string{
		{"그W", "ᄀW"}, {"흐W", "ᄒW"}, {"크W", "ᄏW"},
		{"ᄂYᅥ", "니어"}, {"ᄃYᅥ", "디어"}, {"ᄅYᅥ", "리어"},
		{"Yᅵ", "ᅵ"}, {"Yᅡ", "ᅣ"}, {"Yᅢ", "ᅤ"},
		{"Yᅥ", "ᅧ"}, {"Yᅦ", "ᅨ"}, {"Yᅩ", "ᅭ"}, {"Yᅮ", "ᅲ"},
		{"Wᅡ", "ᅪ"}, {"Wᅢ", "ᅫ"}, {"Wᅥ", "ᅯ"}, {"Wᅩ", "ᅯ"},
		{"Wᅮ", "ᅮ"}, {"Wᅦ", "ᅰ"}, {"Wᅵ", "ᅱ"},
		{"ᅳᅵ", "ᅴ"}, {"Y", "ᅵ"}, {"W", "ᅮ"},
	}
	for _, pair := range pairs {
		s = strings.ReplaceAll(s, pair[0], pair[1])
	}
	return s
}

// ConvertEng converts English words in a string to Hangul
func ConvertEng(s string, cmu CMUDict) string {
	if cmu == nil {
		return s
	}

	re := regexp.MustCompile(`[A-Za-z']+`)
	engWords := re.FindAllString(s, -1)

	// Deduplicate
	seen := make(map[string]bool)
	for _, engWord := range engWords {
		if seen[engWord] {
			continue
		}
		seen[engWord] = true

		word := strings.ToLower(engWord)
		arpabets, ok := cmu[word]
		if !ok {
			continue
		}

		phonemes := adjust(arpabets)
		var ret strings.Builder

		for i := 0; i < len(phonemes); i++ {
			p := phonemes[i]
			pPrev := "^"
			if i > 0 {
				pPrev = phonemes[i-1]
			}
			pNext := "$"
			if i < len(phonemes)-1 {
				pNext = phonemes[i+1]
			}
			pNext2 := "$"
			if i < len(phonemes)-2 {
				pNext2 = phonemes[i+2]
			}

			shortVowels := []string{"AE", "AH", "AX", "EH", "IH", "IX", "UH"}
			vowels := "AEIOUY"
			consonants := "BCDFGHJKLMNPQRSTVWXZ"
			syllableFinalOrConsonants := "$BCDFGHJKLMNPQRSTVWXZ"

			pFirst := ""
			if len(p) > 0 {
				pFirst = string(p[0])
			}
			pPrevFirst2 := ""
			if len(pPrev) >= 2 {
				pPrevFirst2 = pPrev[:2]
			}
			pNextFirst := ""
			if len(pNext) > 0 {
				pNextFirst = string(pNext[0])
			}
			pNext2First := ""
			if len(pNext2) > 0 {
				pNext2First = string(pNext2[0])
			}

			// Rule 1: 무성 파열음 ([p], [t], [k])
			if p == "P" || p == "T" || p == "K" {
				if containsStr(shortVowels, pPrevFirst2) && pNext == "$" {
					ret.WriteString(toJongseong(p))
				} else if containsStr(shortVowels, pPrevFirst2) && !strings.Contains("AEIOULRMN", pNextFirst) {
					ret.WriteString(toJongseong(p))
				} else if strings.Contains("$BCDFGHJKLMNPQRSTVWXYZ", pNextFirst) {
					ret.WriteString(toChoseong(p))
					ret.WriteString("ᅳ")
				} else {
					ret.WriteString(toChoseong(p))
				}
			} else if p == "B" || p == "D" || p == "G" {
				// Rule 2: 유성 파열음
				ret.WriteString(toChoseong(p))
				if strings.Contains(syllableFinalOrConsonants, pNextFirst) {
					ret.WriteString("ᅳ")
				}
			} else if p == "S" || p == "Z" || p == "F" || p == "V" || p == "TH" || p == "DH" || p == "SH" || p == "ZH" {
				// Rule 3: 마찰음
				ret.WriteString(toChoseong(p))

				if p == "S" || p == "Z" || p == "F" || p == "V" || p == "TH" || p == "DH" {
					if strings.Contains(syllableFinalOrConsonants, pNextFirst) {
						ret.WriteString("ᅳ")
					}
				} else if p == "SH" {
					if pNextFirst == "$" {
						ret.WriteString("ᅵ")
					} else if strings.Contains(consonants, pNextFirst) {
						ret.WriteString("ᅲ")
					} else {
						ret.WriteString("Y")
					}
				} else if p == "ZH" {
					if strings.Contains(syllableFinalOrConsonants, pNextFirst) {
						ret.WriteString("ᅵ")
					}
				}
			} else if p == "TS" || p == "DZ" || p == "CH" || p == "JH" {
				// Rule 4: 파찰음
				ret.WriteString(toChoseong(p))

				if strings.Contains(syllableFinalOrConsonants, pNextFirst) {
					if p == "TS" || p == "DZ" {
						ret.WriteString("ᅳ")
					} else {
						ret.WriteString("ᅵ")
					}
				}
			} else if p == "M" || p == "N" || p == "NG" {
				// Rule 5: 비음
				if (p == "M" || p == "N") && strings.Contains(vowels, pNextFirst) {
					ret.WriteString(toChoseong(p))
				} else {
					ret.WriteString(toJongseong(p))
				}
			} else if p == "L" {
				// Rule 6: 유음
				if pPrev == "^" {
					ret.WriteString(toChoseong(p))
				} else if strings.Contains("$BCDFGHJKLPQRSTVWXZ", pNextFirst) {
					ret.WriteString(toJongseong(p))
				} else if pPrev == "M" || pPrev == "N" {
					ret.WriteString(toChoseong(p))
				} else if strings.Contains(vowels, pNextFirst) {
					ret.WriteString("ᆯᄅ")
				} else if (pNext == "M" || pNext == "N") && !strings.Contains(vowels, pNext2First) {
					ret.WriteString("ᆯ르")
				}
			} else if p == "ER" {
				// Custom: ER
				if strings.Contains(vowels, string(pPrev[0])) {
					ret.WriteString("ᄋ")
				}
				ret.WriteString(toJungseong(p))
				if strings.Contains(vowels, pNextFirst) {
					ret.WriteString("ᄅ")
				}
			} else if p == "R" {
				// Custom: R
				if strings.Contains(vowels, pNextFirst) {
					ret.WriteString(toChoseong(p))
				}
			} else if strings.Contains("AEIOU", pFirst) {
				// Rule 8: 중모음
				ret.WriteString(toJungseong(p))
			} else {
				ret.WriteString(toChoseong(p))
			}
		}

		result := reconstruct(ret.String())
		result = Compose(result)

		// Remove remaining jamo
		reJamo := regexp.MustCompile(`[\x{1100}-\x{11FF}]`)
		result = reJamo.ReplaceAllString(result, "")

		s = strings.ReplaceAll(s, engWord, result)
	}

	return s
}

// containsStr checks if a slice contains a string
func containsStr(slice []string, s string) bool {
	for _, item := range slice {
		if item == s {
			return true
		}
	}
	return false
}
