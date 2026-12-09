package fixturetests

import "testing"

// TestOutputFixture47Certificate checks the institute heading, certificate
// title, issue metadata, and the full-page background image.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture47Certificate(t *testing.T) {
	committed := readCommittedOps(t, "fixture-47-certificate.pdf")
	fresh := freshOps(t, "fixture-47-certificate.html")

	assertPageOpsMatch(t, committed, fresh)

	assertOpsTextRun(
		t,
		committed,
		1,
		"NORTHSTAR LEARNING INSTITUTE",
		173.944,
		761.349,
		14.4,
		"LiberationSans-Bold",
		[3]float64{138.0 / 255,
			96.0 / 255,
			26.0 / 255},
	)
	assertOpsTextRun(
		t,
		committed,
		1,
		"Certificate of Completion",
		109.417,
		666.125,
		30.4,
		"LiberationSans-Bold",
		[3]float64{36.0 / 255,
			52.0 / 255,
			71.0 / 255},
	)
	assertOpsTextRun(
		t,
		committed,
		1,
		"Amara Okafor",
		217.971,
		595.172,
		25.6,
		"LiberationSans-Regular",
		[3]float64{36.0 / 255,
			52.0 / 255,
			71.0 / 255},
	)
	assertOpsImageBox(t, committed, 1, -83.25, 112.116, 585.234, 828.774)

	assertFixtureOpsShape(t, committed, 1, 16, 12, 0, 1, [4]float64{0, 0, 595, 842})
}
