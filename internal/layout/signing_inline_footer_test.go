package layout

import (
	"math"
	"strings"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
)

//nolint:gocognit,gocyclo,cyclop,funlen // Regression matrix checks text and paired decoration movement.
func TestSigningInlineFooterKeepsTextAndDecorationsTogether(t *testing.T) {
	t.Parallel()

	const src = `<!DOCTYPE html><html><body>
    <table style="position:fixed;bottom:-195px;right:-85px">
      <td style="text-align:right;border-right:1px solid #2f67bb;padding-bottom:0;padding-top:0">
        <div class="credentials">
          <div>03.01.2000 00:00:00 +0300 (MSK)</div>
          <span>0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef</span>
        </div>
      </td>
      <td style="padding-bottom:0">
        <div class="stamp-content">
          <svg width="140" height="30" viewBox="105 -25 100 70" style="margin-top:auto;margin-bottom:auto">
            <path d="M0 0H125V20H0Z" fill="#2f67bb"/>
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
	var hashY, dateY, dividerY, dividerH, imageY, imageH float64

	for _, operation := range res.Ops {
		switch {
		case operation.Kind == OpText && strings.Contains(operation.Text, "0123456789abcdef"):
			hashY = operation.Y
		case operation.Kind == OpText && strings.Contains(operation.Text, "03.01.2000"):
			dateY = operation.Y
		case operation.Kind == OpImage:
			imageY, imageH = operation.Y, operation.H
		case operation.Kind == OpLine && operation.W == 0:
			dividerY, dividerH = operation.Y, operation.H
		}
	}

	if hashY == 0 || dateY == 0 || dividerH == 0 || imageH == 0 {
		t.Fatal("footer operations missing")
	}

	if math.Abs(hashY-791.376) > 0.002 || math.Abs(dateY-785.376) > 0.002 {
		t.Errorf("text moved: date %.3f hash %.3f; want existing baselines 785.376 and 791.376", dateY, hashY)
	}

	if gap := dividerY + dividerH - hashY; gap < 4.5 || gap > 6.5 {
		t.Errorf("divider bottom gap %.3fpt, want below the unchanged hash near its 2mm margin", gap)
	}

	if gap := imageY + imageH - hashY; gap < 3.3 || gap > 3.8 {
		t.Errorf("SVG viewport bottom gap %.3fpt, want Wicked-relative alignment near 3.6pt", gap)
	}

	if math.Abs(imageY-dividerY-0.6) > 0.001 {
		t.Errorf("SVG top offset %.3fpt, want the existing 1px cell padding", imageY-dividerY)
	}

	for _, testCase := range []struct {
		name, media, position, extra string
		absolute                     bool
		zoom                         float64
		wantShift                    bool
	}{
		{name: "print 0.6", media: "print", position: "fixed", zoom: 0.6, wantShift: true},
		{name: "print 0.8", media: "print", position: "fixed", zoom: 0.8, wantShift: true},
		{name: "print 1", media: "print", position: "fixed", zoom: 1, wantShift: true},
		{name: "print 1.27", media: "print", position: "fixed", zoom: 1.27, wantShift: true},
		{name: "screen", media: "screen", position: "fixed", zoom: 0.8},
		{name: "flow", media: "print", position: "static", zoom: 0.8},
		{name: "absolute SVG", media: "print", position: "fixed", absolute: true, zoom: 0.8},
		{name: "no inline margins", media: "print", position: "fixed", extra: ".credentials{margin:0!important}", zoom: 0.8},
		{
			name: "text already has higher baseline", media: "print", position: "fixed",
			extra: ".credentials{font-size:24px!important}", zoom: 0.8,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			implicit := strings.Replace(src, "position:fixed", "position:"+testCase.position, 1)
			if testCase.absolute {
				implicit = strings.Replace(implicit, "margin-top:auto;margin-bottom:auto", "position:absolute;top:32%", 1)
			}
			explicit := strings.Replace(implicit, "<td", "<tr><td", 1)
			explicit = strings.Replace(explicit, "</table>", "</tr></table>", 1)
			render := func(html string) *Result {
				t.Helper()
				result, err := Layout(mustParse(t, html), Options{
					Width: 537.75, Height: 784.5, Media: testCase.media, Zoom: testCase.zoom,
					Sheets:     []*css.Stylesheet{styles, sheet(t, "td{vertical-align:baseline}"+testCase.extra)},
					Background: true,
				})

				if err != nil {
					t.Fatal(err)
				}

				return result
			}
			before, after := inlineFooterPaint(render(explicit)), inlineFooterPaint(render(implicit))

			if !near(before.hash, after.hash) || !near(before.date, after.date) {
				t.Fatalf("decoration repair moved text: before %+v after %+v", before, after)
			}
			dividerShift, imageShift := after.divider-before.divider, after.image-before.image

			if !near(dividerShift, imageShift) || (testCase.wantShift && dividerShift <= 0) ||
				(!testCase.wantShift && !near(dividerShift, 0)) {
				t.Errorf("unexpected decoration shift: divider %.3f image %.3f; want shift=%v",
					dividerShift, imageShift, testCase.wantShift)
			}
		})
	}
}

type inlineFooterPositions struct {
	hash, date, divider, image float64
}

func inlineFooterPaint(result *Result) inlineFooterPositions {
	var pos inlineFooterPositions

	for _, operation := range result.Ops {
		switch {
		case operation.Kind == OpText && strings.Contains(operation.Text, "0123456789abcdef"):
			pos.hash = operation.Y
		case operation.Kind == OpText && strings.Contains(operation.Text, "03.01.2000"):
			pos.date = operation.Y
		case operation.Kind == OpImage:
			pos.image = operation.Y
		case operation.Kind == OpLine && operation.W == 0:
			pos.divider = operation.Y
		}
	}

	return pos
}
