package layout

import "testing"

func TestFakeBoldForLatin1Only(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		text string
		want bool
	}{
		{name: "latin", text: "Date", want: true},
		{name: "cyrillic", text: "Дата операции", want: false},
		{name: "cyrillic with punctuation", text: "Отчёт №00/00 - ООО «Тесты Тест»", want: false},
		{name: "han", text: "漢字", want: false},
		{name: "hiragana", text: "かな", want: false},
		{name: "katakana", text: "カナ", want: false},
		{name: "hangul", text: "한글", want: false},
		{name: "cjk punctuation", text: "日本。", want: false},
		{name: "mixed latin and cyrillic", text: "Date дата", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := FakeBoldFor(&Op{Bold: true, Text: tt.text}); got != tt.want {
				t.Errorf("FakeBoldFor(%q) = %v, want %v", tt.text, got, tt.want)
			}
		})
	}
}
