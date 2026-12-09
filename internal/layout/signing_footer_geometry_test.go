package layout

import (
	"math"
	"strings"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
)

//nolint:cyclop,funlen // Keep the footer geometry contract together for one fixture.
func TestSigningHashFooterGeometry(t *testing.T) {
	t.Parallel()

	const src = `<!DOCTYPE html><html><body>
    <table style="position:fixed;bottom:-195px;right:90px">
      <td style="text-align:right;border-right:1px solid #2f67bb;padding-bottom:0;padding-top:0">
        <div class="credentials">
          <div>02.01.2000 00:00:00 +0300 (MSK)</div>
          <span>0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef</span>
        </div>
      </td>
      <td style="padding-bottom:0">
        <div class="stamp-content">
          <svg width="140" height="30" viewBox="180 0 225 140" style="position:absolute;top:32%">
            <path d="M0 0H401V56H0Z" fill="#2f67bb"/>
          </svg>
        </div>
      </td>
    </table>
  </body></html>`
	styles := sheet(t, `
body{width:210mm;height:297mm;margin:0}
th,td{padding-bottom:.5rem}
tr{border-bottom:1px solid #2f67bb}
`+".stamp-content{font-family:sans-serif;font-weight:300;font-size:.75rem;"+
		"box-sizing:border-box;margin:auto;display:inline-block;border:none;padding:0}"+
		`
.credentials{display:inline-block;margin:2mm;color:#2f67bb;font-family:sans-serif;font-weight:300;font-size:.6rem}
`)
	res, err := Layout(mustParse(t, src), Options{
		Width: 537.75, Height: 784.5, Media: "print", Zoom: 0.8,
		Sheets: []*css.Stylesheet{styles}, Background: true,
	})

	if err != nil {
		t.Fatal(err)
	}

	cell := findBox(t, res, "td")
	table := findBox(t, res, "table")
	svg := findBox(t, res, "svg")
	var divider *Op

	for i := range res.Ops {
		operation := &res.Ops[i]
		if operation.Kind == OpLine && operation.W == 0 &&
			math.Abs(operation.X+operation.Width/2-cell.x-cell.w) < 0.01 {
			divider = operation
		}

		if operation.Kind == OpText && strings.Contains(operation.Text, "02.01.2000") {
			if math.Abs(operation.Size-6) > 0.001 {
				t.Errorf("date font size = %.3fpt, want 6pt (Qt rounds 9.6px to 10px before print zoom)", operation.Size)
			}
		}
	}

	if divider == nil {
		t.Fatal("footer divider missing")
	}
	x, top, width, height, stroke := divider.PaintLineGeometry()

	if math.Abs(x+stroke/2-(cell.x+cell.w)) > 0.001 {
		t.Errorf("divider outer edge %.3f, want cell edge %.3f", x+stroke/2, cell.x+cell.w)
	}

	if !near(top, cell.y) || !near(height, cell.height) || width != 0 {
		t.Errorf("divider y=%.3f h=%.3f, want full cell y=%.3f h=%.3f", top, height, cell.y, cell.height)
	}

	if math.Abs(cell.height-21.00586) > 0.12 {
		t.Errorf("divider height %.3fpt, want Wicked near 21.006pt", cell.height)
	}

	if math.Abs(svg.x-(cell.x+cell.w+1.8)) > 0.001 {
		t.Errorf("SVG x %.3f, want cell edge + spacing + padding %.3f", svg.x, cell.x+cell.w+1.8)
	}

	if !near(svg.y, table.y+table.height*0.32) {
		t.Errorf("SVG top %.3f, want 32%% of positioned table %.3f", svg.y, table.y+table.height*0.32)
	}
}
