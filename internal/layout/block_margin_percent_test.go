package layout

import (
	"math"
	"strings"
	"testing"
)

func TestBlockHorizontalMarginUsesContainingWidth(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name, declaration string
		left, width       float64
	}{
		{"left", "margin-left:60%", 240, 160},
		{"right", "margin-right:25%", 0, 300},
		{"negative", "margin-left:-10%", -40, 440},
		{"shorthand", "margin:0 10% 0 20%", 80, 280},
		{"calc", "margin-left:calc(50% - 10pt)", 190, 210},
		{"override", "margin:0 20%;margin-left:10pt", 10, 310},
		{"auto", "width:100pt;margin-left:10%;margin-right:auto", 40, 100},
		{"logical", "margin-inline-start:60%", 240, 160},
		{"logical-rtl", "direction:rtl;margin-inline-end:60%", 240, 160},
		{"reset", "margin-left:60%;margin:0", 0, 400},
		{"auto-reset", "margin-left:60%;width:100pt;margin:0 auto", 150, 100},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			res := layoutHTML(t, `<div class="outer"><div class="inner">text</div></div>`,
				sheet(t, `body{margin:0}.outer{width:400pt}.inner{`+testCase.declaration+`}`))
			outer := findBoxByClass(t, res, "outer")
			inner := findBoxByClass(t, res, "inner")

			if got := inner.x - outer.x; math.Abs(got-testCase.left) > 0.01 {
				t.Errorf("left margin = %g, want %g", got, testCase.left)
			}

			if math.Abs(inner.w-testCase.width) > 0.01 {
				t.Errorf("width = %g, want %g", inner.w, testCase.width)
			}
		})
	}
}

func TestBlockPercentageMarginsAtDifferentWidthsAndZoom(t *testing.T) {
	t.Parallel()

	for _, zoom := range []float64{0.8, 1, 1.27} {
		res := layoutHTMLZoom(t, `<div class="wide"><div class="child">wide</div></div>
<div class="narrow"><div class="child">narrow</div></div>`, zoom,
			sheet(t, `body{margin:0}.wide{width:400pt}.narrow{width:200pt}.child{margin-left:60%}`))
		for _, class := range []string{"wide", "narrow"} {
			parent := findBoxByClass(t, res, class)
			if len(parent.children) != 1 {
				t.Fatalf("%s: expected one child, got %d", class, len(parent.children))
			}
			child := parent.children[0]

			if got, want := child.x-parent.x, parent.w*0.6; math.Abs(got-want) > 0.01 {
				t.Errorf("zoom %g, %s: margin = %g, want %g", zoom, class, got, want)
			}

			if got, want := child.w, parent.w*0.4; math.Abs(got-want) > 0.01 {
				t.Errorf("zoom %g, %s: width = %g, want %g", zoom, class, got, want)
			}
		}
	}
}

func TestBankAddresseeWrapsInsideRemainingContainerWidth(t *testing.T) {
	t.Parallel()

	res := layoutHTML(t, `<div class="container"><div class="addressee">
<p>В АО КБ «Тестобанк»</p>
<p>Консалтинговый центр по валютному контролю</p>
</div></div>`, sheet(t, `
body{margin:0;font-size:16px;font-family:Arial}
.container{width:790px}
.addressee{margin-left:60%}
p{margin:0;padding:0}
`))
	container := findBoxByClass(t, res, "container")
	addressee := findBoxByClass(t, res, "addressee")

	if math.Abs(addressee.w-container.w*0.4) > 0.01 {
		t.Errorf("addressee width = %g, want %g", addressee.w, container.w*0.4)
	}
	var beforeY, afterY float64

	for _, operation := range res.Ops {
		if operation.Kind != OpText {
			continue
		}

		if strings.Contains(operation.Text, "Консалтинговый") {
			beforeY = operation.Y
		}

		if strings.Contains(operation.Text, "контролю") {
			afterY = operation.Y
		}
	}

	if beforeY == 0 || afterY <= beforeY {
		t.Fatalf("expected контролю on a later line, got y=%g and %g", beforeY, afterY)
	}
}
