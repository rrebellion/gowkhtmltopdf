package fixturetests

import "testing"

// TestOutputFixture48ShippingDocument checks the document heading and the
// final delivery instruction in the one-page shipping sample.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture48ShippingDocument(t *testing.T) {
	committed := readCommittedOps(t, "fixture-48-shipping-document.pdf")
	fresh := freshOps(t, "fixture-48-shipping-document.html")

	assertPageOpsMatch(t, committed, fresh)

	assertOpsTextRun(
		t,
		committed,
		1,
		"Packing List and Shipping Document",
		28.346,
		802.002,
		14.4,
		"LiberationSans-Bold",
		[3]float64{18.0 / 255,
			79.0 / 255,
			98.0 / 255},
	)
	assertOpsTextRun(
		t,
		committed,
		1,
		"signing delivery.",
		104.745,
		597.573,
		7.2,
		"LiberationSans-Regular",
		[3]float64{34.0 / 255,
			34.0 / 255,
			34.0 / 255},
	)
	assertOpsStrokeSegment(
		t,
		committed,
		1,
		29.4,
		782,
		565.35,
		782,
		[3]float64{18.0 / 255,
			79.0 / 255,
			98.0 / 255},
		1.8,
	)

	assertFixtureOpsShape(t, committed, 1, 39, 438, 7, 0, [4]float64{0, 0, 595, 842})
}
