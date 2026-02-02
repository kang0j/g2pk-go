package g2pk

import (
	"regexp"
	"strings"
)

var ruleID2Text map[string]string

func init() {
	ruleID2Text = GetRuleID2Text()
}

// Jyeo applies rule 5.1: 용언의 활용형에 나타나는 '져, 쪄, 쳐'는 [저, 쩌, 처]로 발음
func Jyeo(inp string, descriptive, verbose bool) string {
	rule := ruleID2Text["5.1"]

	re := regexp.MustCompile(`([ᄌᄍᄎ])ᅧ`)
	out := re.ReplaceAllString(inp, "${1}ᅥ")

	Gloss(verbose, out, inp, rule)
	return out
}

// Ye applies rule 5.2: '예, 례' 이외의 'ㅖ'는 [ㅔ]로도 발음
func Ye(inp string, descriptive, verbose bool) string {
	rule := ruleID2Text["5.2"]
	out := inp

	if descriptive {
		re := regexp.MustCompile(`([ᄀᄁᄃᄄᄅᄆᄇᄈᄌᄍᄎᄏᄐᄑᄒ])ᅨ`)
		out = re.ReplaceAllString(inp, "${1}ᅦ")
	}

	Gloss(verbose, out, inp, rule)
	return out
}

// ConsonantUi applies rule 5.3: 자음을 첫소리로 가지고 있는 음절의 'ㅢ'는 [ㅣ]로 발음
func ConsonantUi(inp string, descriptive, verbose bool) string {
	rule := ruleID2Text["5.3"]

	re := regexp.MustCompile(`([ᄀᄁᄂᄃᄄᄅᄆᄇᄈᄉᄊᄌᄍᄎᄏᄐᄑᄒ])ᅴ`)
	out := re.ReplaceAllString(inp, "${1}ᅵ")

	Gloss(verbose, out, inp, rule)
	return out
}

// JosaUi applies rule 5.4.2: 조사 '의'는 [ㅔ]로 발음함도 허용
func JosaUi(inp string, descriptive, verbose bool) string {
	rule := ruleID2Text["5.4.2"]
	var out string

	if descriptive {
		out = strings.ReplaceAll(inp, "의/J", "에")
	} else {
		out = strings.ReplaceAll(inp, "/J", "")
	}

	Gloss(verbose, out, inp, rule)
	return out
}

// VowelUi applies rule 5.4.1: 단어의 첫음절 이외의 '의'는 [ㅣ]로 발음함도 허용
func VowelUi(inp string, descriptive, verbose bool) string {
	rule := ruleID2Text["5.4.1"]
	out := inp

	if descriptive {
		re := regexp.MustCompile(`(\Sᄋ)ᅴ`)
		out = re.ReplaceAllString(inp, "${1}ᅵ")
	}

	Gloss(verbose, out, inp, rule)
	return out
}

// Jamo applies rule 16: 한글 자모의 이름 발음 규칙
func Jamo(inp string, descriptive, verbose bool) string {
	rule := ruleID2Text["16"]
	out := inp

	// 디귿 -> 디그시
	re1 := regexp.MustCompile(`([그])ᆮᄋ`)
	out = re1.ReplaceAllString(out, "${1}ᄉ")

	// 지읒, 치읓, 티읕, 히읗
	re2 := regexp.MustCompile(`([으])[ᆽᆾᇀᇂ]ᄋ`)
	out = re2.ReplaceAllString(out, "${1}ᄉ")

	// 키읔
	re3 := regexp.MustCompile(`([으])[ᆿ]ᄋ`)
	out = re3.ReplaceAllString(out, "${1}ᄀ")

	// 피읖
	re4 := regexp.MustCompile(`([으])[ᇁ]ᄋ`)
	out = re4.ReplaceAllString(out, "${1}ᄇ")

	Gloss(verbose, out, inp, rule)
	return out
}

// Rieulgiyeok applies rule 11.1: 용언의 어간 말음 'ㄺ'은 'ㄱ' 앞에서 [ㄹ]로 발음
func Rieulgiyeok(inp string, descriptive, verbose bool) string {
	rule := ruleID2Text["11.1"]
	out := inp

	re := regexp.MustCompile(`ᆰ/P([ᄀᄁ])`)
	out = re.ReplaceAllString(out, "ᆯᄁ")

	Gloss(verbose, out, inp, rule)
	return out
}

// Rieulbieub applies rule 25: 어간 받침 'ㄼ, ㄾ' 뒤에 결합되는 어미의 첫소리
func Rieulbieub(inp string, descriptive, verbose bool) string {
	rule := ruleID2Text["25"]
	out := inp

	pairs := [][2]string{
		{`([ᆲᆴ])/Pᄀ`, "${1}ᄁ"},
		{`([ᆲᆴ])/Pᄃ`, "${1}ᄄ"},
		{`([ᆲᆴ])/Pᄉ`, "${1}ᄊ"},
		{`([ᆲᆴ])/Pᄌ`, "${1}ᄍ"},
	}

	for _, pair := range pairs {
		re := regexp.MustCompile(pair[0])
		out = re.ReplaceAllString(out, pair[1])
	}

	Gloss(verbose, out, inp, rule)
	return out
}

// VerbNieun applies rule 24: 어간 받침 'ㄴ(ㄵ), ㅁ(ㄻ)' 뒤에 결합되는 어미의 첫소리
func VerbNieun(inp string, descriptive, verbose bool) string {
	rule := ruleID2Text["24"]
	out := inp

	pairs := [][2]string{
		{`([ᆫᆷ])/Pᄀ`, "${1}ᄁ"},
		{`([ᆫᆷ])/Pᄃ`, "${1}ᄄ"},
		{`([ᆫᆷ])/Pᄉ`, "${1}ᄊ"},
		{`([ᆫᆷ])/Pᄌ`, "${1}ᄍ"},

		{`ᆬ/Pᄀ`, "ᆫᄁ"},
		{`ᆬ/Pᄃ`, "ᆫᄄ"},
		{`ᆬ/Pᄉ`, "ᆫᄊ"},
		{`ᆬ/Pᄌ`, "ᆫᄍ"},

		{`ᆱ/Pᄀ`, "ᆷᄁ"},
		{`ᆱ/Pᄃ`, "ᆷᄄ"},
		{`ᆱ/Pᄉ`, "ᆷᄊ"},
		{`ᆱ/Pᄌ`, "ᆷᄍ"},
	}

	for _, pair := range pairs {
		re := regexp.MustCompile(pair[0])
		out = re.ReplaceAllString(out, pair[1])
	}

	Gloss(verbose, out, inp, rule)
	return out
}

// Balb applies rule 10.1: '밟-'은 자음 앞에서 [밥]으로 발음
func Balb(inp string, descriptive, verbose bool) string {
	rule := ruleID2Text["10.1"]
	out := inp

	syllableFinalOrConsonants := `($|[^ᄋᄒ])`

	// 밟다 -> 밥따 (바 = 바 in jamo form)
	re1 := regexp.MustCompile(`(바)ᆲ(` + syllableFinalOrConsonants + `)`)
	out = re1.ReplaceAllString(out, "${1}ᆸ${2}")

	// 넓죽하다, 넓둥글다 (너 = 너 in jamo form)
	re2 := regexp.MustCompile(`(너)ᆲ([ᄌᄍ]ᅮ|[ᄃᄄ]ᅮ)`)
	out = re2.ReplaceAllString(out, "${1}ᆸ${2}")

	Gloss(verbose, out, inp, rule)
	return out
}

// Palatalize applies rule 17: 받침 'ㄷ, ㅌ(ㄾ)'이 모음 'ㅣ'와 결합되는 경우
func Palatalize(inp string, descriptive, verbose bool) string {
	rule := ruleID2Text["17"]
	out := inp

	// ㄷ + ㅇ + ㅣ/ㅕ -> ㅈ + ㅣ/ㅕ
	re1 := regexp.MustCompile(`ᆮᄋ([ᅵᅧ])`)
	out = re1.ReplaceAllString(out, "ᄌ${1}")

	// ㅌ + ㅇ + ㅣ/ㅕ -> ㅊ + ㅣ/ㅕ
	re2 := regexp.MustCompile(`ᇀᄋ([ᅵᅧ])`)
	out = re2.ReplaceAllString(out, "ᄎ${1}")

	// ㄾ + ㅇ + ㅣ/ㅕ -> ㄹㅊ + ㅣ/ㅕ
	re3 := regexp.MustCompile(`ᆴᄋ([ᅵᅧ])`)
	out = re3.ReplaceAllString(out, "ᆯᄎ${1}")

	// ㄷ + ㅎ + ㅣ -> ㅊ + ㅣ
	re4 := regexp.MustCompile(`ᆮᄒ([ᅵ])`)
	out = re4.ReplaceAllString(out, "ᄎ${1}")

	Gloss(verbose, out, inp, rule)
	return out
}

// ModifyingRieul applies rule 27: 관형사형 '-[으]ㄹ' 뒤에 연결되는 자음
func ModifyingRieul(inp string, descriptive, verbose bool) string {
	rule := ruleID2Text["27"]
	out := inp

	pairs := [][2]string{
		{`ᆯ/E ᄀ`, "ᆯ ᄁ"},
		{`ᆯ/E ᄃ`, "ᆯ ᄄ"},
		{`ᆯ/E ᄇ`, "ᆯ ᄈ"},
		{`ᆯ/E ᄉ`, "ᆯ ᄊ"},
		{`ᆯ/E ᄌ`, "ᆯ ᄍ"},

		{"ᆯ걸", "ᆯ껄"},
		{"ᆯ밖에", "ᆯ빠께"},
		{"ᆯ세라", "ᆯ쎄라"},
		{"ᆯ수록", "ᆯ쑤록"},
		{"ᆯ지라도", "ᆯ찌라도"},
		{"ᆯ지언정", "ᆯ찌언정"},
		{"ᆯ진대", "ᆯ찐대"},
	}

	for _, pair := range pairs {
		re := regexp.MustCompile(pair[0])
		out = re.ReplaceAllString(out, pair[1])
	}

	Gloss(verbose, out, inp, rule)
	return out
}

// ApplySpecialRules applies all special pronunciation rules in order
func ApplySpecialRules(inp string, descriptive, verbose bool) string {
	funcs := []func(string, bool, bool) string{
		Jyeo,
		Ye,
		ConsonantUi,
		JosaUi,
		VowelUi,
		Jamo,
		Rieulgiyeok,
		Rieulbieub,
		VerbNieun,
		Balb,
		Palatalize,
		ModifyingRieul,
	}

	result := inp
	for _, f := range funcs {
		result = f(result, descriptive, verbose)
	}
	return result
}
