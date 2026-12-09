package layout

import (
	"strings"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
	"github.com/rrebellion/gowkhtmltopdf/internal/html"
)

// accessionStampTestHTML keeps the table-width reproduction self-contained.
// Company names and identifiers below are synthetic test data.
//
//nolint:lll // The raw HTML is a saved reproduction fixture.
const accessionStampTestHTML = `<!DOCTYPE html>
<html>
<head>
  <meta charset="utf-8">
  <title>Штамп: регрессия ширины таблицы</title>
  <style>
    body { pagging-top: 1.5rem; }
    .stamp { text-align: left; position: relative; display: inline-block; }
    th, td { padding-bottom: .5rem; }
    tr { border-bottom: 1px solid #2f67bb; }
    .stamp-content {
      font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Oxygen,
        Ubuntu, Cantarell, 'Open Sans', 'Helvetica Neue', sans-serif, sans-serif;
      font-weight: 300;
      font-size: .75rem;
      box-sizing: border-box;
      max-width: 80rem;
      margin: 1rem;
      display: inline-block;
      border: 2px solid;
      border-radius: 10px;
      padding: 1rem 0;
      color: rgb(47, 103, 187);
    }
    .stamp-row {
      display: flex;
      margin: .5rem;
      padding-bottom: .75rem;
      padding-left: 1rem;
    }
    .stamp-cell-content {
      margin: .25rem 1rem 0 .5rem;
      display: flex;
      width: 14rem;
      vertical-align: top;
      text-align: left;
    }
    .stamp-cell-content-start {
      margin: .25rem 1rem .5rem .5rem;
      display: flex;
      width: 8rem;
      padding-left: 1rem;
      vertical-align: top;
      text-align: left;
    }
    svg { position: absolute; margin: -.75rem; }
  </style>
</head>
<body>
  <div class="stamp">
    <div class="stamp-content">
      <svg width="140" height="43" viewBox="0 0 334 127"
           xmlns="http://www.w3.org/2000/svg">
        <path d="M0 50h334v27H0z" fill="#2f67bb"/>
      </svg>
      <table>
        <tbody style="padding:.75rem">
          <tr class="stamp-row" style="margin-bottom:1rem;margin-top:-.25rem">
            <th class="stamp-cell-content-start"></th>
            <th class="stamp-cell-content">Лицо, подписавшее документ</th>
            <th class="stamp-cell-content">Тип подписи</th>
            <th class="stamp-cell-content">Дата и время подписания</th>
          </tr>
          <tr class="stamp-row" style="margin-top:.5rem;border-bottom:1px solid #2f67bb">
            <td class="stamp-cell-content-start">Подписант</td>
            <td class="stamp-cell-content">ООО «Тестовый PDF» (ИНН: 000000000000)</td>
            <td class="stamp-cell-content">Подписано неквалифицированной простой подписью ООО "Тесты Тест" по доверенности ООО «Тестовый PDF»</td>
            <td class="stamp-cell-content">01.01.2000 00:00:00 GMT +0300</td>
          </tr>
          <tr class="stamp-row" style="margin-top:.5rem;border-bottom:1px solid #2f67bb">
            <td class="stamp-cell-content-start">Подписант</td>
            <td class="stamp-cell-content">ООО "Тесты Тест" (ИНН: 0000000000)</td>
            <td class="stamp-cell-content">Подписано неквалифицированной простой подписью</td>
            <td class="stamp-cell-content">01.01.2000 00:00:00 GMT +0300</td>
          </tr>
          <tr class="stamp-row">
            <td class="stamp-cell-content-start">Контрольная сумма документа</td>
            <td class="stamp-cell-content" style="width:35rem" colspan="3">0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</body>
</html>`

func TestSavedAccessionStampReproFitsPrintableWidth(t *testing.T) {
	t.Parallel()

	root := mustParse(t, accessionStampTestHTML)
	var cssText strings.Builder
	root.Walk(func(node *html.Node) {
		if node.Type == html.ElementNode && node.Name == "style" {
			for _, child := range node.Children {
				if child.Type == html.TextNode {
					cssText.WriteString(child.Text)
				}
			}
		}
	})
	styles := sheet(t, cssText.String())
	const printableW = 538.6
	res, err := Layout(root, Options{
		Width: printableW, Height: 800, Sheets: []*css.Stylesheet{styles},
		Background: true, Zoom: 0.8,
	})

	if err != nil {
		t.Fatal(err)
	}

	if res.MaxContentX > printableW+0.1 {
		var culprit Op
		for _, op := range res.Ops {
			if op.X+op.W > culprit.X+culprit.W {
				culprit = op
			}
		}

		t.Fatalf("saved stamp repro reaches %.1fpt beyond printable width %.1fpt (zoom %.3f); rightmost op=%+v",
			res.MaxContentX, printableW, printableW/res.MaxContentX, culprit)
	}
}

func TestInlineBlockLegacyTableFitsItsBorder(t *testing.T) {
	t.Parallel()

	res := layoutHTML(t, `<html><body>
<div class="stamp"><table><tbody>
<tr><th></th><th>Signer</th><th>Type</th><th>Date</th></tr>
<tr><td>Signer</td><td>Company</td><td>Signed with a long delegated signature</td>
<td>01.01.2000 00:00:00 GMT +0300</td></tr>
<tr><td colspan="3">Checksum</td></tr>
</tbody></table></div>
</body></html>`, sheet(t, `
body { margin: 0; font-size: 9pt }
.stamp { display: inline-block; position: relative; border: 2px solid; padding: 1rem 0 }
tr, th, td { display: flex }
th, td { width: 14rem; margin: .25rem 1rem 0 .5rem }
`))

	stamp := findBox(t, res, "div")
	table := findBox(t, res, "table")

	if right := table.x + table.w; right > stamp.x+stamp.w+0.01 {
		t.Fatalf("table right edge %.2f overflows inline-block border right edge %.2f",
			right, stamp.x+stamp.w)
	}

	if res.MaxContentX > testViewport+0.1 {
		t.Fatalf("painted content right edge %.2f exceeds viewport %.2f; smart shrinking would be triggered",
			res.MaxContentX, testViewport)
	}
}

func TestTableCellContentBoxWidthIncludesHorizontalPadding(t *testing.T) {
	t.Parallel()

	res := layoutHTML(t, `<html><body>
<table><tr>
  <td class="padded">left cell</td><td class="border-box">right cell</td>
</tr></table>
</body></html>`, sheet(t, `
body { margin: 0 }
.padded { width: 80px; padding-left: 16px }
.border-box { width: 80px; padding-left: 16px; box-sizing: border-box }
`))

	table := findBox(t, res, "table")
	if len(table.children) != 2 {
		t.Fatalf("table has %d cells, want 2", len(table.children))
	}
	wantMin := pxToPt(80 + 16)

	if got := table.children[0].w; got+0.01 < wantMin {
		t.Fatalf("first table cell width %.2fpt omits horizontal padding; want at least %.2fpt",
			got, wantMin)
	}
	wantBorderBox := pxToPt(80)

	if got := table.children[1].w; got+0.01 < wantBorderBox {
		t.Fatalf("border-box table cell width %.2fpt, want at least %.2fpt", got, wantBorderBox)
	}
}

//nolint:cyclop // The test checks the full authored signature wrapping contract.
func TestAccessionStampSignatureTextLines(t *testing.T) {
	t.Parallel()

	root := mustParse(t, accessionStampTestHTML)
	var cssText strings.Builder
	root.Walk(func(node *html.Node) {
		if node.Type == html.ElementNode && node.Name == "style" {
			for _, child := range node.Children {
				if child.Type == html.TextNode {
					cssText.WriteString(child.Text)
				}
			}
		}
	})
	res, err := Layout(root, Options{
		Width: 538.6, Height: 800, Sheets: []*css.Stylesheet{sheet(t, cssText.String())},
		Background: true, Zoom: 0.8,
	})

	if err != nil {
		t.Fatal(err)
	}
	var signatureLines []string

	for _, op := range res.Ops {
		if op.Kind == OpText && op.X > 230 && op.X < 378 && op.Y > 40 && op.Y < 74 {
			signatureLines = append(signatureLines, op.Text)
		}
	}
	wantLines := []string{
		"Подписано неквалифицированной",
		"простой подписью ООО \"Тесты",
		"Тест\" по доверенности ООО",
		"«Тестовый PDF»",
	}

	if got := strings.Join(signatureLines, "\n"); got != strings.Join(wantLines, "\n") {
		t.Fatalf("signature lines = %q, want %q", signatureLines, wantLines)
	}
}

func TestAbsoluteSVGStaticPositionIncludesNegativeMargins(t *testing.T) {
	t.Parallel()

	const markup = `<html><body>
<div class="anchor">anchor<svg width="20" height="10" viewBox="0 0 20 10" style="position:absolute;margin:-10px">
<rect width="20" height="10" fill="#2f67bb"/></svg></div>
</body></html>`
	noMargin := layoutHTML(t, strings.Replace(markup, "margin:-10px", "margin:0", 1),
		sheet(t, `body{margin:0}.anchor{position:relative}`))
	negativeMargin := layoutHTML(t, markup, sheet(t, `body{margin:0}.anchor{position:relative}`))
	plainSVG := findBox(t, noMargin, "svg")
	marginedSVG := findBox(t, negativeMargin, "svg")

	if !near(marginedSVG.x-plainSVG.x, -7.5) || !near(marginedSVG.y-plainSVG.y, -7.5) {
		t.Fatalf("negative margins shifted SVG by (%.2f, %.2f), want (-7.50, -7.50)",
			marginedSVG.x-plainSVG.x, marginedSVG.y-plainSVG.y)
	}
}
