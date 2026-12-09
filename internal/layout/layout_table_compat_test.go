package layout

import (
	"strings"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
	"github.com/rrebellion/gowkhtmltopdf/internal/html"
)

func TestLegacyFlexTableRowsAndCellsKeepSemanticTableLayout(t *testing.T) {
	t.Parallel()

	cssSheet := sheet(t, `tr, th, td { display: flex }`)
	res := layoutHTML(t, `<html><body><table>
<tbody>
<tr><th>Signer</th><th>Signature</th><th>Date</th></tr>
<tr><td>Company</td><td>Signed with RSA</td><td>11:02</td></tr>
<tr><td colspan="2">Checksum</td><td>abc123</td></tr>
</tbody></table></body></html>`, cssSheet)

	var text strings.Builder

	for _, op := range res.Ops {
		if op.Kind == OpText {
			text.WriteString(op.Text)
			text.WriteByte(' ')
		}
	}

	for _, want := range []string{
		"Signer", "Signature", "Date", "Company", "Signed with RSA", "11:02", "Checksum", "abc123",
	} {
		if !strings.Contains(text.String(), want) {
			t.Errorf("table text %q missing from layout output %q", want, text.String())
		}
	}
}

func TestLegacyTableRowFlexMarginsDoNotAffectRowSpacing(t *testing.T) {
	t.Parallel()

	const document = `<html><body><table><tbody>
<tr class="row"><td>first</td></tr>
<tr class="row"><td>second</td></tr>
</tbody></table></body></html>`
	styles := sheet(t, `tr.row { display:flex; margin:10px 0 } td { display:flex }`)
	res := layoutHTML(t, document, styles)
	withoutMargins := layoutHTML(t, document, sheet(t, `tr.row { display:flex; margin:0 } td { display:flex }`))

	if err := paginateOps(t.Context(), res, 800); err != nil {
		t.Fatal(err)
	}

	if err := paginateOps(t.Context(), withoutMargins, 800); err != nil {
		t.Fatal(err)
	}
	withGap, plainGap := rowTextGap(res), rowTextGap(withoutMargins)

	if !near(withGap, plainGap) {
		t.Fatalf(
			"legacy table row margins changed row gap from %.2f to %.2f; table-row margins should be ignored",
			plainGap, withGap,
		)
	}
}

func rowTextGap(res *Result) float64 {
	baselines := map[string]float64{}

	for _, op := range res.Ops {
		if op.Kind == OpText && (strings.Contains(op.Text, "first") || strings.Contains(op.Text, "second")) {
			baselines[op.Text] = op.Y
		}
	}

	return baselines["second"] - baselines["first"]
}

func TestPaginationNormalizationPreservesAuthoredTablePadding(t *testing.T) {
	t.Parallel()

	res := layoutHTML(t, `<html><body><table><tbody>
<tr><td>first</td></tr><tr><td>second</td></tr>
</tbody></table></body></html>`,
		sheet(t, `td { padding-bottom:12px }`))
	gap := func() float64 {
		baselines := map[string]float64{}

		for _, op := range res.Ops {
			if op.Kind == OpText && (strings.Contains(op.Text, "first") || strings.Contains(op.Text, "second")) {
				baselines[op.Text] = op.Y
			}
		}

		return baselines["second"] - baselines["first"]
	}

	before := gap()

	if err := paginateOps(t.Context(), res, 800); err != nil {
		t.Fatal(err)
	}
	after := gap()

	if !near(after, before) {
		t.Fatalf("pagination changed authored padded-row gap from %.2f to %.2f", before, after)
	}
}

func TestMeasuredTableCellDoesNotRegisterAbsoluteSVG(t *testing.T) {
	t.Parallel()

	res := layoutHTML(t,
		`<html><body>
`+
			`<div style="position:absolute;top:20px">
`+
			`  <table><tbody><tr><th style="padding-top:24px"><svg `+
			`width="20" height="10" viewBox="0 0 20 10" style="position:absolute">
`+
			`    <rect width="20" height="10" fill="#2f67bb"/>
`+
			`  </svg>heading</th></tr></tbody></table>
`+
			`</div>
</body></html>`,
		sheet(t, `tr, th { display:flex }`),
	)

	images := opsOfKind(res, OpImage)
	if len(images) != 1 {
		t.Fatalf("absolute SVG emitted %d image ops, want 1", len(images))
	}
	cell := findBox(t, res, "th")
	svg := findBox(t, res, "svg")
	wantY := cell.y + cell.style.PaddingTop

	if !near(svg.y, wantY) {
		t.Fatalf("absolute SVG y %.2f, want static cell-content y %.2f", svg.y, wantY)
	}
}

func TestBorderShorthandDefaultsToComputedCurrentColor(t *testing.T) {
	t.Parallel()

	root, err := html.Parse(`<html><body><div class="stamp"></div></body></html>`)
	if err != nil {
		t.Fatal(err)
	}
	styles := resolveStyles(root, []*css.Stylesheet{
		sheet(t, `.stamp { border: 2px solid; color: #2f67bb }`),
	}, "print", testViewport, 800)
	stamp := findElementByName(root, "div")
	style := styles[stamp]

	if style.BorderTop.Color != style.Color {
		t.Fatalf("border color = %v, computed color = %v; want currentColor", style.BorderTop.Color, style.Color)
	}
}
