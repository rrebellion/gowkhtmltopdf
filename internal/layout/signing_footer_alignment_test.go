package layout

import (
	"strings"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
)

//nolint:cyclop,funlen // One footer regression checks text, divider, table, and SVG geometry.
func TestFixedTableFooterRetainsStaticSVGPositionAndCellBaseline(t *testing.T) {
	t.Parallel()

	src := `<html><body>
<table style="position:fixed;bottom:-195px;right:90px">
<td style="text-align:right;border-right:1px solid #2f67bb;padding-bottom:0;padding-top:0">
<div class="credentials"><div>01.01.2000 00:00:00 +0300 (MSK)</div>
<span>TESTTOKEN0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789TESTTOKEN0123456789` +
		`ABCD</span></div>
</td>
<td style="padding-bottom:0"><div class="stamp-content">
<svg width="140" height="30" viewBox="180 0 225 140" style="position:absolute;top:32%">
<path d="M0 0V55.8772H83.8946V0Z" fill="#2f67bb"/>
</svg></div></td>
</table>
</body></html>`
	styles := sheet(t, `
body{margin:0;width:210mm;height:297mm}
td{padding-bottom:.5rem}
`+".stamp-content{font-family:-apple-system,BlinkMacSystemFont,"+
		"'Segoe UI',Roboto,Oxygen,Ubuntu,Cantarell,'Open Sans','Helvetica Neue',"+
		"sans-serif,sans-serif;font-weight:300;font-size:.75rem;box-sizing:border-box;"+
		"margin:auto;display:inline-block;border:none;padding:0}\n"+
		".credentials{display:inline-block;margin:2mm;color:#2f67bb;font-family:"+
		"-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Oxygen,Ubuntu,Cantarell,"+
		"'Open Sans','Helvetica Neue',sans-serif,sans-serif;font-weight:300;"+
		"font-size:.6rem}\n")
	const pageW, pageH, pageMargin = 595.28, 841.89, 28.346
	res, err := Layout(mustParse(t, src), Options{
		Width: pageW - 2*pageMargin, Height: pageH - 2*pageMargin,
		Sheets: []*css.Stylesheet{styles}, Background: true, Zoom: 0.8,
	})

	if err != nil {
		t.Fatalf("Layout: %v", err)
	}

	var dateY, tokenY, separatorX, separatorY, separatorH float64
	foundDate, foundToken, foundSeparator := false, false, false
	leftCell := findBox(t, res, "td")

	for _, operation := range res.Ops {
		switch {
		case operation.Kind == OpText && strings.Contains(operation.Text, "01.01.2000"):
			dateY, foundDate = operation.Y, true
		case operation.Kind == OpText && strings.Contains(operation.Text, "TESTTOKEN"):
			tokenY, foundToken = operation.Y, true
		case operation.Kind == OpLine && operation.W == 0 &&
			near(operation.X+operation.Width/2, leftCell.x+leftCell.w):
			separatorX, separatorY, separatorH, foundSeparator =
				operation.X, operation.Y+operation.H, operation.H, true
		}
	}

	if !foundDate || !foundToken || !foundSeparator {
		t.Fatalf("footer ops missing: date=%v token=%v separator=%v ops=%+v",
			foundDate, foundToken, foundSeparator, res.Ops)
	}
	contentH := pageH - 2*pageMargin

	if dateY < 0 || dateY > contentH || tokenY < 0 || tokenY > contentH {
		t.Fatalf("fixed footer text is outside the page: date y=%.2f token y=%.2f content height=%.2f",
			dateY, tokenY, contentH)
	}
	table := findBox(t, res, "table")
	svg := findBox(t, res, "svg")
	var cells []*box

	for _, child := range table.children {
		if child.kind == boxKindCell {
			cells = append(cells, child)
		}
	}

	if len(cells) != 2 {
		t.Fatalf("fixed footer has %d table cells, want 2", len(cells))
	}

	if cells[1].w >= svg.w/2 {
		t.Fatalf("SVG-only cell width %.2f includes out-of-flow SVG width %.2f",
			cells[1].w, svg.w)
	}
	wantSVGY := table.y + table.height*32/100

	if !near(svg.y, wantSVGY) {
		t.Fatalf("absolute SVG y %.2f, want %.2f (32%% of positioned table height %.2f)",
			svg.y, wantSVGY, table.height)
	}

	if svg.x <= separatorX {
		t.Fatalf("absolute SVG x %.2f is not to the right of separator x %.2f", svg.x, separatorX)
	}

	if pageX := separatorX + pageMargin; pageX < 506 || pageX > 510 {
		t.Fatalf("fixed footer separator page x %.2f, want reference x near 508pt", pageX)
	}

	if tokenY <= dateY {
		t.Fatalf("token baseline %.2f is not below date baseline %.2f", tokenY, dateY)
	}

	if gap := separatorY - tokenY; gap < 4.5 || gap > 6.5 {
		t.Fatalf("last text baseline is %.2fpt above separator bottom %.2f; want reference alignment",
			gap, separatorY)
	}

	if !near(separatorH, leftCell.height) {
		t.Fatalf("separator height %.2f, left table-cell height %.2f; want the divider to match the cell",
			separatorH, leftCell.height)
	}
}

func TestAbsoluteSVGInFlexHeaderFollowsCellBaseline(t *testing.T) {
	t.Parallel()

	measure := func(tall bool) (float64, float64) {
		t.Helper()
		extra := ""

		if tall {
			extra = `<th style="font-size:24px">TALL</th>`
		}
		src := `<html><body><table><tr>
<th style="display:flex"><svg width="150" height="40" viewBox="290 0 50 170" ` +
			`style="position:absolute"><path d="M0 0H84V56H0Z" fill="#2f67bb"/></svg>HEADER</th>` + extra + `
</tr></table></body></html>`
		res := layoutHTML(t, src, sheet(t, `body{margin:0} th{padding-top:2mm;padding-bottom:2mm}`))

		var headerY, svgY float64

		for _, operation := range res.Ops {
			if operation.Kind == OpText && strings.Contains(operation.Text, "HEADER") {
				headerY = operation.Y
			}

			if operation.Kind == OpImage && operation.Positioned {
				svgY = operation.Y
			}
		}

		return headerY, svgY
	}
	baseHeader, baseSVG := measure(false)
	tallHeader, tallSVG := measure(true)

	if !near(tallHeader-baseHeader, tallSVG-baseSVG) {
		t.Fatalf(
			"absolute SVG moved %.2f while header moved %.2f during row baseline alignment",
			tallSVG-baseSVG, tallHeader-baseHeader,
		)
	}
}

func TestVerticalDividerUsesButtCaps(t *testing.T) {
	t.Parallel()

	if got := pdfLineCapForLine(&Op{W: 0, H: 20}); got != pdfLineCapButt {
		t.Fatalf("vertical divider cap = %d, want butt (%d)", got, pdfLineCapButt)
	}

	if got := pdfLineCapForLine(&Op{W: 20, H: 0}); got != pdfLineCapSquare {
		t.Fatalf("horizontal border cap = %d, want square (%d)", got, pdfLineCapSquare)
	}
}
