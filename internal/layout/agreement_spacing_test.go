package layout

import (
	"strings"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
)

//nolint:cyclop,funlen,lll // One long authored agreement verifies its spacing as a single flow.
func TestAgreementBlockSpacingMatchesReference(t *testing.T) {
	t.Parallel()

	src := `<html><head><style>
body { pagging-top: 1.5rem; }
h1 { text-align:center; line-height:20px; font:18px 'Roboto'; font-weight:bold; margin-left:2.5rem; font-family:sans-serif; }
p.agreement-date { margin:20px; text-align:right; line-height:16px; font:14px 'Roboto'; font-family:sans-serif; }
p.main { text-align:justify; line-height:16px; font:14px 'Roboto'; font-family:sans-serif; color:#000; margin-left:2.5rem; }
ul { list-style-type:none }
li { margin:10px 0 0; text-align:justify; line-height:16px; font:14px 'Roboto'; font-family:sans-serif; }
p { margin:0; font:14px 'Roboto'; font-family:sans-serif; }
</style></head><body>
<h1>ДОГОВОР ОКАЗАНИЯ УСЛУГ №000</h1>
<p style="text-align:left;margin-left:2.5rem">г. Тестов
  <span class="agreement-date" style="float:right;">01 января 2000<br></span>
</p>
<br>
<p class="main"><b>ООО «Тестовый PDF»</b>, именуемое в дальнейшем «Заказчик», в лице Генерального директора <b>Тестова Теста Тестовича</b>, действующего на основании Устава, с одной стороны, и <b>Тестова Тест Тестовна</b>, именуемый(ая) в дальнейшем «Исполнитель», применяющий(ая) специальный налоговый режим «Налог на профессиональный доход», с другой стороны, в дальнейшем совместно именуемые «Стороны», заключили настоящий Договор оказания услуг (далее по тексту – «Договор») о нижеследующем:</p>
<h1><br>1.&emsp;&emsp;ЭЛЕКТРОННЫЙ СЕРВИС «Тесты Тест»</h1>
<ul><li>1.1.&emsp;Настоящий Договор, является Типовым договором и заключается Сторонами.</li></ul>
</body></html>`
	parsed := sheet(t, `
body { pagging-top: 1.5rem; }
h1 { text-align:center; line-height:20px; font:18px 'Roboto'; font-weight:bold; margin-left:2.5rem; font-family:sans-serif; }
p.agreement-date { margin:20px; text-align:right; line-height:16px; font:14px 'Roboto'; font-family:sans-serif; }
p.main { text-align:justify; line-height:16px; font:14px 'Roboto'; font-family:sans-serif; color:#000; margin-left:2.5rem; }
ul { list-style-type:none }
li { margin:10px 0 0; text-align:justify; line-height:16px; font:14px 'Roboto'; font-family:sans-serif; }
p { margin:0; font:14px 'Roboto'; font-family:sans-serif; }
`)
	root := mustParse(t, src)
	res, err := Layout(root, Options{
		Width: 595.28 - 2*28.346, Height: 841.89 - 2*28.346,
		Sheets: []*css.Stylesheet{parsed}, Background: true, Zoom: .8,
	})

	if err != nil {
		t.Fatal(err)
	}
	var cityY, firstTextY, lastIntroY, headingY, firstItemY float64
	operations := res.Ops

	for _, operation := range operations {
		if operation.Kind != OpText {
			continue
		}

		switch {
		case strings.Contains(operation.Text, "г. Тестов"):
			cityY = operation.Y
		case strings.Contains(operation.Text, "ООО"):
			firstTextY = operation.Y
		case strings.Contains(operation.Text, "нижеследующ"):
			lastIntroY = operation.Y
		case strings.Contains(operation.Text, "ЭЛЕКТРОННЫЙ СЕРВИС"):
			headingY = operation.Y
		case strings.Contains(operation.Text, "Настоящий"):
			firstItemY = operation.Y
		}
	}

	for name, y := range map[string]float64{
		"city": cityY, "intro": firstTextY, "intro end": lastIntroY,
		"section heading": headingY, "first list item": firstItemY,
	} {
		if y == 0 {
			t.Fatalf("missing text position for %s", name)
		}
	}

	if gap := firstTextY - cityY; gap < 17 || gap > 19 {
		t.Errorf("city-to-intro gap = %.2fpt, want one blank line near 18pt", gap)
	}

	if gap := headingY - lastIntroY; gap < 27 || gap > 29.5 {
		t.Errorf("intro-to-heading gap = %.2fpt, want reference near 28.2pt", gap)
	}

	if gap := firstItemY - headingY; gap < 17.4 || gap > 19.8 {
		t.Errorf("heading-to-first-item gap = %.2fpt, want reference near 18.6pt", gap)
	}
}
