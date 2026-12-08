package fixturetests

import "testing"

// TestOutputFixture27CJKFontpath checks the CJK heading and the Latin fallback
// run resolved from the configured font paths.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture27CJKFontpath(t *testing.T) {
	committed := readCommittedOps(t, "fixture-27-cjk-fontpath.pdf")
	fresh := freshOps(t, "fixture-27-cjk-fontpath.html")

	assertPageOpsMatch(t, committed, fresh)

	dark := [3]float64{17.0 / 255, 17.0 / 255, 17.0 / 255}
	assertOpsTextRun(t, committed, 1, "Hello", 134.1, 778.567, 11.2, "NotoSansKR-HangulSubset", dark)
	assertOpsTextRun(t, committed, 1, "mixed", 164.538, 778.567, 11.2, "NotoSansKR-HangulSubset", dark)

	assertFixtureOpsShape(t, committed, 1, 24, 0, 0, 0, [4]float64{0, 0, 595, 842})
}
