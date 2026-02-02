package g2pk

import "strings"

// Link1 applies rule 13: 홑받침이나 쌍받침이 모음으로 시작된 조사나 어미와 결합
func Link1(inp string, descriptive, verbose bool) string {
	rule := ruleID2Text["13"]
	out := inp

	pairs := [][2]string{
		{"ᆨᄋ", "ᄀ"},
		{"ᆩᄋ", "ᄁ"},
		{"ᆫᄋ", "ᄂ"},
		{"ᆮᄋ", "ᄃ"},
		{"ᆯᄋ", "ᄅ"},
		{"ᆷᄋ", "ᄆ"},
		{"ᆸᄋ", "ᄇ"},
		{"ᆺᄋ", "ᄉ"},
		{"ᆻᄋ", "ᄊ"},
		{"ᆽᄋ", "ᄌ"},
		{"ᆾᄋ", "ᄎ"},
		{"ᆿᄋ", "ᄏ"},
		{"ᇀᄋ", "ᄐ"},
		{"ᇁᄋ", "ᄑ"},
	}

	for _, pair := range pairs {
		out = strings.ReplaceAll(out, pair[0], pair[1])
	}

	Gloss(verbose, out, inp, rule)
	return out
}

// Link2 applies rule 14: 겹받침이 모음으로 시작된 조사나 어미와 결합
func Link2(inp string, descriptive, verbose bool) string {
	rule := ruleID2Text["14"]
	out := inp

	pairs := [][2]string{
		{"ᆪᄋ", "ᆨᄊ"},
		{"ᆬᄋ", "ᆫᄌ"},
		{"ᆰᄋ", "ᆯᄀ"},
		{"ᆱᄋ", "ᆯᄆ"},
		{"ᆲᄋ", "ᆯᄇ"},
		{"ᆳᄋ", "ᆯᄊ"},
		{"ᆴᄋ", "ᆯᄐ"},
		{"ᆵᄋ", "ᆯᄑ"},
		{"ᆹᄋ", "ᆸᄊ"},
	}

	for _, pair := range pairs {
		out = strings.ReplaceAll(out, pair[0], pair[1])
	}

	Gloss(verbose, out, inp, rule)
	return out
}

// Link3 applies rule 15: 받침 뒤에 모음으로 시작되는 실질 형태소가 연결
func Link3(inp string, descriptive, verbose bool) string {
	rule := ruleID2Text["15"]
	out := inp

	pairs := [][2]string{
		{"ᆨ ᄋ", " ᄀ"},
		{"ᆩ ᄋ", " ᄁ"},
		{"ᆫ ᄋ", " ᄂ"},
		{"ᆮ ᄋ", " ᄃ"},
		{"ᆯ ᄋ", " ᄅ"},
		{"ᆷ ᄋ", " ᄆ"},
		{"ᆸ ᄋ", " ᄇ"},
		{"ᆺ ᄋ", " ᄉ"},
		{"ᆻ ᄋ", " ᄊ"},
		{"ᆽ ᄋ", " ᄌ"},
		{"ᆾ ᄋ", " ᄎ"},
		{"ᆿ ᄋ", " ᄏ"},
		{"ᇀ ᄋ", " ᄐ"},
		{"ᇁ ᄋ", " ᄑ"},

		{"ᆪ ᄋ", "ᆨ ᄊ"},
		{"ᆬ ᄋ", "ᆫ ᄌ"},
		{"ᆰ ᄋ", "ᆯ ᄀ"},
		{"ᆱ ᄋ", "ᆯ ᄆ"},
		{"ᆲ ᄋ", "ᆯ ᄇ"},
		{"ᆳ ᄋ", "ᆯ ᄊ"},
		{"ᆴ ᄋ", "ᆯ ᄐ"},
		{"ᆵ ᄋ", "ᆯ ᄑ"},
		{"ᆹ ᄋ", "ᆸ ᄊ"},
	}

	for _, pair := range pairs {
		out = strings.ReplaceAll(out, pair[0], pair[1])
	}

	Gloss(verbose, out, inp, rule)
	return out
}

// Link4 applies rule 12.4: 'ㅎ(ㄶ, ㅀ)' 뒤에 모음으로 시작된 어미나 접미사가 결합
func Link4(inp string, descriptive, verbose bool) string {
	rule := ruleID2Text["12.4"]
	out := inp

	pairs := [][2]string{
		{"ᇂᄋ", "ᄋ"},
		{"ᆭᄋ", "ᄂ"},
		{"ᆶᄋ", "ᄅ"},
	}

	for _, pair := range pairs {
		out = strings.ReplaceAll(out, pair[0], pair[1])
	}

	Gloss(verbose, out, inp, rule)
	return out
}

// ApplyLinkingRules applies all linking rules in order
func ApplyLinkingRules(inp string, descriptive, verbose bool) string {
	funcs := []func(string, bool, bool) string{
		Link1,
		Link2,
		Link3,
		Link4,
	}

	result := inp
	for _, f := range funcs {
		result = f(result, descriptive, verbose)
	}
	return result
}
