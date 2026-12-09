package layout

import (
	"fmt"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
	"github.com/rrebellion/gowkhtmltopdf/internal/html"
)

func TestTableBottomMarginSurvivesNestedWrappers(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name       string
		wrapperCSS string
		mainCSS    string
		bodyZoom   string
		wantDelta  float64
	}{
		{name: "plain", wantDelta: 24},
		{name: "collapses-not-adds", wrapperCSS: "margin-bottom: 12pt", wantDelta: 12},
		{name: "padding-stops-collapse", wrapperCSS: "padding-bottom: 4pt", wantDelta: 24},
		{name: "border-stops-collapse", wrapperCSS: "border-bottom: 1pt solid black", wantDelta: 24},
		{name: "flow-root-stops-collapse", wrapperCSS: "display: flow-root", wantDelta: 24},
		{name: "min-height-stops-collapse", wrapperCSS: "min-height: 1pt", wantDelta: 24},
		{name: "flex-item-without-min-height", mainCSS: "min-height: 0", wantDelta: 24},
		{name: "body-zoom", bodyZoom: "zoom: 1.27", wantDelta: 24 * 1.27},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			footerY := func(margin float64) float64 {
				t.Helper()
				root, err := html.Parse(`<html><body><div class="page"><main><div><article>
					<table><tr><td>Entry</td></tr></table>
					</article></div></main><footer>Footer</footer></div></body></html>`)

				if err != nil {
					t.Fatal(err)
				}
				sheet, err := css.Parse(fmt.Sprintf(`
					body { margin: 0; %s; }
					.page { display: flex; flex-direction: column; }
					main { flex: 1 0 auto; min-height: 1pt; %s; }
					article { %s; }
					table { border-collapse: collapse; margin-bottom: %gpt; }
					td { padding: 0; }
				`, testCase.bodyZoom, testCase.mainCSS, testCase.wrapperCSS, margin))

				if err != nil {
					t.Fatal(err)
				}
				result, err := Layout(root, Options{
					Width: 400, Height: 800, Zoom: 0.8, Sheets: []*css.Stylesheet{sheet},
				})

				if err != nil {
					t.Fatal(err)
				}

				return textOp(t, result, "Footer").Y
			}
			if got, want := footerY(24)-footerY(0), testCase.wantDelta*0.8; !near(got, want) {
				t.Errorf("footer shift = %.3fpt, want %.3fpt", got, want)
			}
		})
	}
}
