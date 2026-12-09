package layout

import (
	"fmt"
	"testing"
)

func TestEmptyBlockMarginsCollapseOnce(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name   string
		middle string
		css    string
		gap    float64
	}{
		{"empty", `<p></p>`, "", 20},
		{"whitespace", "<p> \n </p>", "", 20},
		{"comment", `<p><!-- empty --></p>`, "", 20},
		{"chain", `<p></p><p></p>`, "", 20},
		{"previous-margin", `<p></p>`, ".before { margin-bottom:30pt }", 30},
		{"next-margin", `<p></p>`, ".after { margin-top:30pt }", 30},
		{"wrapper", `<section><p></p></section>`, "", 20},
		{"padding", `<p></p>`, "p { padding:2pt 0 }", 36},
		{"border", `<p></p>`, "p { border-top:1pt solid black }", 33},
		{"min-height", `<p></p>`, "p { min-height:3pt }", 35},
		{"flow-root", `<p></p>`, "p { display:flow-root }", 32},
		{"flex-item", `<section style="display:flex;flex-direction:column"><p></p></section>`, "", 32},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			styles := sheet(t, `body { margin:0; font-size:12pt; line-height:12pt }
				p { margin:12pt 0 20pt } section { margin:0 }
				`+testCase.css)
			source := `<body><div class="before">Before</div>` + testCase.middle +
				`<div class="after">After</div></body>`
			res := layoutHTML(t, source, styles)
			base := layoutHTML(t, `<body><div>Before</div><div>After</div></body>`,
				sheet(t, `body { margin:0; font-size:12pt; line-height:12pt }`))
			got := textOp(t, res, "After").Y - textOp(t, base, "After").Y

			if !near(got, testCase.gap) {
				t.Fatalf("extra gap = %.3fpt, want %.3fpt", got, testCase.gap)
			}
		})
	}
}

func TestCommissionHeaderEmptyParagraphSpacing(t *testing.T) {
	t.Parallel()

	for _, zoom := range []float64{0.8, 1, 1.27} {
		t.Run(fmt.Sprint(zoom), func(t *testing.T) {
			t.Parallel()

			styles := sheet(t, `body { margin:0; font-size:12pt; line-height:12pt }
				p { margin:12pt 0 } header { overflow:hidden }`)
			malformedMarkup := `<body><header><p>Address</p>` +
				`<p style="font-weight:bold;text-decoration:underline"><div>Company</div></p>` +
				`</header><main>Report</main></body>`
			canonicalMarkup := `<body><header><p>Address</p>` +
				`<div style="margin-bottom:12pt">Company</div>` +
				`</header><main>Report</main></body>`
			res := layoutHTMLZoom(t, malformedMarkup, zoom, styles)
			canonical := layoutHTMLZoom(t, canonicalMarkup, zoom, styles)

			for _, text := range []string{"Address", "Company", "Report"} {
				got, want := textOp(t, res, text).Y, textOp(t, canonical, text).Y
				if !near(got, want) {
					t.Errorf("%s baseline = %.3fpt, want %.3fpt", text, got, want)
				}
			}

			for _, op := range res.Ops {
				if op.Kind == OpLine {
					t.Fatal("company underline returned")
				}
			}
		})
	}
}
