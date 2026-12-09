package fixturetests

import "testing"

// TestOutputFixture35GridMinmaxIntrinsic checks the minmax and masonry
// headings that bookend the intrinsic sizing demonstrations.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture35GridMinmaxIntrinsic(t *testing.T) {
	committed := readCommittedOps(t, "fixture-35-grid-minmax-intrinsic.pdf")
	fresh := freshOps(t, "fixture-35-grid-minmax-intrinsic.html")

	assertPageOpsMatch(t, committed, fresh)

	dark := [3]float64{34.0 / 255, 34.0 / 255, 34.0 / 255}
	label := [3]float64{51.0 / 255, 51.0 / 255, 51.0 / 255}

	assertOpsTextRun(
		t,
		committed,
		1,
		"Grid minmax / intrinsic / subgrid / masonry",
		36.5,
		805.165,
		10.4,
		"LiberationSans-Bold",
		dark,
	)
	assertOpsTextRun(t, committed, 1, "minmax() + fr floors", 36.5, 790.288, 8, "LiberationSans-Bold", label)
	assertOpsTextRun(t, committed, 1, "Masonry packing", 36.5, 639.888, 8, "LiberationSans-Bold", label)

	assertFixtureOpsShape(t, committed, 1, 26, 60, 18, 0, [4]float64{0, 0, 595, 842})
}
