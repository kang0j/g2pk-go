package g2pk

import (
	"testing"
)

func TestH2J(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"가", "가"},
		{"각", "각"},
		{"한글", "한글"},
		{"학교", "학교"},
		{"hello", "hello"}, // non-Hangul should pass through
	}

	for _, tt := range tests {
		result := H2J(tt.input)
		if result != tt.expected {
			t.Errorf("H2J(%q) = %q, expected %q", tt.input, result, tt.expected)
		}
	}
}

func TestJ2H(t *testing.T) {
	tests := []struct {
		cho, jung, jong rune
		expected        rune
	}{
		{'ᄀ', 'ᅡ', 0, '가'},
		{'ᄀ', 'ᅡ', 'ᆨ', '각'},
		{'ᄒ', 'ᅡ', 'ᆫ', '한'},
	}

	for _, tt := range tests {
		var result rune
		if tt.jong == 0 {
			result = J2H(tt.cho, tt.jung)
		} else {
			result = J2H(tt.cho, tt.jung, tt.jong)
		}
		if result != tt.expected {
			t.Errorf("J2H(%c, %c, %c) = %c, expected %c", tt.cho, tt.jung, tt.jong, result, tt.expected)
		}
	}
}

func TestCompose(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"가", "가"},
		{"각", "각"},
		{"한글", "한글"},
	}

	for _, tt := range tests {
		result := Compose(tt.input)
		if result != tt.expected {
			t.Errorf("Compose(%q) = %q, expected %q", tt.input, result, tt.expected)
		}
	}
}

func TestProcessNum(t *testing.T) {
	tests := []struct {
		num      string
		sino     bool
		expected string
	}{
		{"0", true, "영"},
		{"1", true, "일"},
		{"10", true, "십"},
		{"11", true, "십일"},
		{"20", false, "스무"},
		{"123", true, "백이십삼"},
		{"1000", true, "천"},
		{"10000", true, "만"},
	}

	for _, tt := range tests {
		result := ProcessNum(tt.num, tt.sino)
		if result != tt.expected {
			t.Errorf("ProcessNum(%q, %v) = %q, expected %q", tt.num, tt.sino, result, tt.expected)
		}
	}
}

func TestG2pSimple(t *testing.T) {
	g := NewSimple()

	tests := []struct {
		input    string
		expected string
	}{
		// Basic cases (without MeCab, results may differ slightly)
		{"학교", "학꾜"},
		{"읽다", "익따"},
		{"있다", "읻따"},
		{"밟다", "밥따"},
	}

	for _, tt := range tests {
		result := g.ConvertSimple(tt.input)
		if result != tt.expected {
			t.Errorf("Convert(%q) = %q, expected %q", tt.input, result, tt.expected)
		}
	}
}

func TestJyeo(t *testing.T) {
	// 져 -> 저
	input := H2J("져")
	result := Jyeo(input, false, false)
	expected := "저"
	if result != expected {
		t.Errorf("Jyeo(%q) = %q, expected %q", input, result, expected)
	}
}

func TestConsonantUi(t *testing.T) {
	// 희 -> 히 (consonant + ㅢ -> ㅣ)
	input := H2J("희")
	result := ConsonantUi(input, false, false)
	composed := Compose(result)
	expected := "히"
	if composed != expected {
		t.Errorf("ConsonantUi(%q) composed = %q, expected %q", "희", composed, expected)
	}
}

func TestLink1(t *testing.T) {
	// 옷이 -> 오시
	input := H2J("옷이")
	result := Link1(input, false, false)
	composed := Compose(result)
	expected := "오시"
	if composed != expected {
		t.Errorf("Link1 for '옷이' = %q, expected %q", composed, expected)
	}
}

func TestLink2(t *testing.T) {
	// 닭을 -> 달글
	input := H2J("닭을")
	result := Link2(input, false, false)
	composed := Compose(result)
	expected := "달글"
	if composed != expected {
		t.Errorf("Link2 for '닭을' = %q, expected %q", composed, expected)
	}
}

func TestIdioms(t *testing.T) {
	g := NewSimple()

	tests := []struct {
		input    string
		expected string
	}{
		{"mp3", "엠피쓰리"},
		{"의견란", "의견난"},
	}

	for _, tt := range tests {
		result := g.processIdioms(tt.input, false, false)
		if result != tt.expected {
			t.Errorf("processIdioms(%q) = %q, expected %q", tt.input, result, tt.expected)
		}
	}
}

func TestGroup(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"ᅢ", "ᅦ"},
		{"ᅤ", "ᅨ"},
	}

	for _, tt := range tests {
		result := Group(tt.input)
		if result != tt.expected {
			t.Errorf("Group(%q) = %q, expected %q", tt.input, result, tt.expected)
		}
	}
}

// Benchmark tests
func BenchmarkH2J(b *testing.B) {
	text := "대한민국은 민주공화국이다."
	for i := 0; i < b.N; i++ {
		H2J(text)
	}
}

func BenchmarkCompose(b *testing.B) {
	text := H2J("대한민국은 민주공화국이다.")
	for i := 0; i < b.N; i++ {
		Compose(text)
	}
}

func BenchmarkG2pSimple(b *testing.B) {
	g := NewSimple()
	text := "대한민국은 민주공화국이다."
	for i := 0; i < b.N; i++ {
		g.ConvertSimple(text)
	}
}
