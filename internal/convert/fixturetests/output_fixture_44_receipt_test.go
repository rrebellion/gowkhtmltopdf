package fixturetests

import "testing"

// TestOutputFixture44Receipt checks the centered store title, receipt
// metadata, and the green paid status.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture44Receipt(t *testing.T) {
	committed := readCommittedOps(t, "fixture-44-receipt.pdf")
	fresh := freshOps(t, "fixture-44-receipt.html")

	assertPageOpsMatch(t, committed, fresh)

	assertOpsTextRun(
		t,
		committed,
		1,
		"Acme Market",
		255.309,
		791.043,
		13.6,
		"LiberationSans-Bold",
		[3]float64{34.0 / 255,
			34.0 / 255,
			34.0 / 255},
	)
	assertOpsTextRun(
		t,
		committed,
		1,
		"Notebook, recycled paper",
		173.44,
		746.132,
		8,
		"LiberationSans-Regular",
		[3]float64{34.0 / 255,
			34.0 / 255,
			34.0 / 255},
	)
	assertOpsTextRun(
		t,
		committed,
		1,
		"Reusable coffee cup",
		173.175,
		702.488,
		8,
		"LiberationSans-Regular",
		[3]float64{34.0 / 255,
			34.0 / 255,
			34.0 / 255},
	)

	assertFixtureOpsShape(t, committed, 1, 24, 25, 0, 0, [4]float64{0, 0, 595, 842})
}
