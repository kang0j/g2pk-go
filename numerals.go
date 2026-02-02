package g2pk

import (
	"regexp"
	"strings"
)

// BoundNouns is a list of bound nouns preceded by pure Korean numerals
var BoundNouns = strings.Split("군데 권 개 그루 닢 대 두 마리 모 모금 뭇 발 발짝 방 번 벌 보루 살 수 술 시 쌈 움큼 정 짝 채 척 첩 축 켤레 톨 통", " ")

var (
	digits    = "123456789"
	names     = "일이삼사오육칠팔구"
	modifiers = strings.Split("한 두 세 네 다섯 여섯 일곱 여덟 아홉", " ")
	decimals  = strings.Split("열 스물 서른 마흔 쉰 예순 일흔 여든 아흔", " ")
)

// ProcessNum converts an Arabic number string to Korean
// sino: if true, uses sino-Korean numerals (일, 이, ...), otherwise pure Korean (한, 두, ...)
func ProcessNum(num string, sino bool) string {
	num = strings.ReplaceAll(num, ",", "")

	if num == "0" {
		return "영"
	}
	if !sino && num == "20" {
		return "스무"
	}

	digit2name := make(map[byte]string)
	for i := 0; i < len(digits); i++ {
		digit2name[digits[i]] = string([]rune(names)[i])
	}

	digit2mod := make(map[byte]string)
	digit2dec := make(map[byte]string)
	for i := 0; i < len(digits); i++ {
		digit2mod[digits[i]] = modifiers[i]
		digit2dec[digits[i]] = decimals[i]
	}

	var spelledout []string
	numLen := len(num)

	for idx := 0; idx < numLen; idx++ {
		digit := num[idx]
		i := numLen - idx - 1 // position from right

		var name string

		if sino {
			if i == 0 {
				name = digit2name[digit]
			} else if i == 1 {
				name = digit2name[digit] + "십"
				name = strings.Replace(name, "일십", "십", 1)
			}
		} else {
			if i == 0 {
				name = digit2mod[digit]
			} else if i == 1 {
				name = digit2dec[digit]
			}
		}

		if digit == '0' {
			if i%4 == 0 {
				minLen := 3
				if len(spelledout) < minLen {
					minLen = len(spelledout)
				}
				lastThree := spelledout[len(spelledout)-minLen:]
				if strings.Join(lastThree, "") == "" {
					spelledout = append(spelledout, "")
					continue
				}
			} else {
				spelledout = append(spelledout, "")
				continue
			}
		}

		switch i {
		case 2:
			name = digit2name[digit] + "백"
			name = strings.Replace(name, "일백", "백", 1)
		case 3:
			name = digit2name[digit] + "천"
			name = strings.Replace(name, "일천", "천", 1)
		case 4:
			name = digit2name[digit] + "만"
			name = strings.Replace(name, "일만", "만", 1)
		case 5:
			name = digit2name[digit] + "십"
			name = strings.Replace(name, "일십", "십", 1)
		case 6:
			name = digit2name[digit] + "백"
			name = strings.Replace(name, "일백", "백", 1)
		case 7:
			name = digit2name[digit] + "천"
			name = strings.Replace(name, "일천", "천", 1)
		case 8:
			name = digit2name[digit] + "억"
		case 9:
			name = digit2name[digit] + "십"
		case 10:
			name = digit2name[digit] + "백"
		case 11:
			name = digit2name[digit] + "천"
		case 12:
			name = digit2name[digit] + "조"
		case 13:
			name = digit2name[digit] + "십"
		case 14:
			name = digit2name[digit] + "백"
		case 15:
			name = digit2name[digit] + "천"
		}

		spelledout = append(spelledout, name)
	}

	return strings.Join(spelledout, "")
}

// ConvertNum converts an annotated string such that Arabic numerals are spelled out
func ConvertNum(s string) string {
	// Bound Nouns pattern: number + Korean + /B
	re := regexp.MustCompile(`([\d][\d,]*)([ㄱ-힣]+)/B`)
	matches := re.FindAllStringSubmatch(s, -1)

	// Use map to deduplicate
	seen := make(map[string]bool)
	for _, match := range matches {
		if len(match) < 3 {
			continue
		}
		token := match[0]
		if seen[token] {
			continue
		}
		seen[token] = true

		num := match[1]
		bn := match[2]

		var spelledout string
		if containsString(BoundNouns, bn) {
			spelledout = ProcessNum(num, false) // pure Korean
		} else {
			spelledout = ProcessNum(num, true) // sino-Korean
		}

		s = strings.ReplaceAll(s, num+bn+"/B", spelledout+bn+"/B")
	}

	// digit by digit for remaining digits
	digitNames := map[rune]string{
		'0': "영",
		'1': "일",
		'2': "이",
		'3': "삼",
		'4': "사",
		'5': "오",
		'6': "육",
		'7': "칠",
		'8': "팔",
		'9': "구",
	}

	var result strings.Builder
	for _, r := range s {
		if name, ok := digitNames[r]; ok {
			result.WriteString(name)
		} else {
			result.WriteRune(r)
		}
	}

	return result.String()
}

// containsString checks if a slice contains a string
func containsString(slice []string, s string) bool {
	for _, item := range slice {
		if item == s {
			return true
		}
	}
	return false
}
