package fixturetests

import "testing"

// TestOutputFixture63PageLevelDemos checks the dark-scheme title, the fixture
// needle, and the split-box text on the later page.
// Measurements came from scripts/inspect_pdf_ops.py.
func TestOutputFixture63PageLevelDemos(t *testing.T) {
	committed := readCommittedOps(t, "fixture-63-page-level-demos.pdf")
	fresh := freshOps(t, "fixture-63-page-level-demos.html")

	assertPageOpsMatch(t, committed, fresh)

	darkBlue := [3]float64{156.0 / 255, 194.0 / 255, 255.0 / 255}
	assertOpsTextRun(
		t,
		committed,
		1,
		"Page-level demos: fragmentation, footnotes, and color-scheme dark",
		34.016,
		795.614,
		12,
		"LiberationSans-Bold",
		darkBlue,
	)
	assertOpsTextRun(
		t,
		committed,
		1,
		"FIXTURE-63-PAGE-LEVEL",
		38.816,
		782.709,
		7.6,
		"LiberationSans-Regular",
		[3]float64{1,
			1,
			1},
	)
	assertOpsTextRun(
		t,
		committed,
		5,
		"break-inside: auto: this 450pt box splits across the boundary.",
		39.616,
		388.629,
		7.6,
		"LiberationSans-Regular",
		[3]float64{232.0 / 255,
			232.0 / 255,
			232.0 / 255},
	)

	assertFixtureOpsShape(t, committed, 5, 34, 1842, 15, 0, [4]float64{0, 0, 595.28, 841.89})
}
