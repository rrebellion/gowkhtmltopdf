package fixturetests

import "testing"

// TestOutputFixture50LetterTemplate checks the letterhead, signature role,
// and both local image placements.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture50LetterTemplate(t *testing.T) {
	committed := readCommittedOps(t, "fixture-50-letter-template.pdf")
	fresh := freshOps(t, "fixture-50-letter-template.html")

	assertPageOpsMatch(t, committed, fresh)

	assertOpsTextRun(
		t,
		committed,
		1,
		"Northstar Studio",
		64.63,
		750.94,
		16,
		"LiberationSans-Bold",
		[3]float64{16.0 / 255,
			43.0 / 255,
			67.0 / 255},
	)
	assertOpsTextRun(
		t,
		committed,
		1,
		"Editorial director",
		64.63,
		337.024,
		8.4,
		"LiberationSans-Regular",
		[3]float64{36.0 / 255,
			51.0 / 255,
			59.0 / 255},
	)
	assertOpsImageBox(t, committed, 1, 376.149, 718.299, 92.886, 63.496)
	assertOpsImageBox(t, committed, 1, 64.63, 505.82, 1.8, 13.606)

	assertFixtureOpsShape(t, committed, 1, 20, 1, 3, 2, [4]float64{0, 0, 595, 842})
}
