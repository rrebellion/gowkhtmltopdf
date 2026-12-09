package layout

import (
	"strings"
	"testing"
)

func TestParagraphBlockHeaderDoesNotUnderline(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name       string
		markup     string
		underlined bool
	}{
		{"block",
			`<p style="font-weight:bold;text-decoration:underline">` +
				`<div>"Тесты Тест" (ООО "ТЕСТЫ ТЕСТ")</div></p>`, false},
		{"inline",
			`<p style="font-weight:bold;text-decoration:underline">` +
				`<span>"Тесты Тест" (ООО "ТЕСТЫ ТЕСТ")</span></p>`, true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			res := layoutHTML(t, `<header style="text-align:center">`+testCase.markup+`</header>`,
				sheet(t, `p { margin:0 }`))
			var foundText, foundLine bool

			for _, op := range res.Ops {
				if op.Kind == OpText && strings.Contains(op.Text, "Тесты") {
					foundText = true
				}

				if op.Kind == OpLine {
					foundLine = true
				}
			}

			if !foundText {
				t.Fatal("company text missing")
			}

			if foundLine != testCase.underlined {
				t.Fatalf("underline = %v, want %v", foundLine, testCase.underlined)
			}
		})
	}
}
