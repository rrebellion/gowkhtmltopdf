package layout

import "testing"

func TestResolveAbsYPercentTopUsesContainingBlockHeight(t *testing.T) {
	t.Parallel()

	eng := engine{opts: Options{Height: 800}, scale: 1}
	style := ResolvedStyle{TopPercent: 32}
	boxNode := &box{height: 20}

	got := eng.resolveAbsY(style, boxNode, 10, false, 40)
	if !near(got, 22.8) {
		t.Fatalf("top:32%% resolved to y=%g, want 22.8 from containing-block height", got)
	}
}

func TestAbsolutePositionWithoutPositionedAncestorUsesViewportOrigin(t *testing.T) {
	t.Parallel()

	measure := func(bodyMargin string) (float64, float64) {
		t.Helper()
		res := layoutHTML(t, `<html><body><div class="stamp">stamp</div></body></html>`,
			sheet(t, bodyMargin+`.stamp{position:absolute;left:30px;top:100px;width:20px;height:10px}`))
		stamp := findBoxByClass(t, res, "stamp")

		return stamp.x, stamp.y
	}

	defaultX, defaultY := measure("")
	zeroMarginX, zeroMarginY := measure(`body{margin:0}`)

	if !near(defaultX, zeroMarginX) || !near(defaultY, zeroMarginY) {
		t.Fatalf(
			"absolute box without positioned ancestor moved with body margin: "+
				"default=(%.2f,%.2f), body margin 0=(%.2f,%.2f)",
			defaultX, defaultY, zeroMarginX, zeroMarginY,
		)
	}
}

func TestResolveAbsYFixedNegativeBottomPlacesBoxBelowViewport(t *testing.T) {
	t.Parallel()

	eng := engine{opts: Options{Height: 800}, scale: 1}
	style := ResolvedStyle{TopAuto: true, BottomAuto: false, Bottom: -146.25}
	boxNode := &box{height: 30}

	got := eng.resolveAbsY(style, boxNode, 0, true, 0)
	if !near(got, 916.25) {
		t.Fatalf("fixed box with negative bottom resolved to y=%g, want 916.25", got)
	}
}
