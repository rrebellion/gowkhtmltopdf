package fixturetests

import "testing"

// TestOutputFixture39MulticolArticle checks the article heading, a middle
// column continuation, and the last continuation marker.
// Numeric pins refreshed from the regenerated PDF using pdf.ParsePageOps.
func TestOutputFixture39MulticolArticle(t *testing.T) {
	committed := readCommittedOps(t, "fixture-39-multicol-article.pdf")
	fresh := freshOps(t, "fixture-39-multicol-article.html")

	assertPageOpsMatch(t, committed, fresh)

	blue := [3]float64{26.0 / 255, 61.0 / 255, 109.0 / 255}
	body := [3]float64{28.0 / 255, 28.0 / 255, 28.0 / 255}

	assertOpsTextRun(t, committed, 1, "Multicol report article", 28.346, 803.285, 12.8, "LiberationSans-Bold", blue)
	assertOpsTextRun(t, committed, 1, "yankee zulu MC-C22.", 28.346, 122.953, 8.8, "LiberationSans-Regular", body)
	assertOpsTextRun(t, committed, 2, "yankee zulu MC-C39.", 304.04, 486.544, 8.8, "LiberationSans-Regular", body)

	assertFixtureOpsShape(t, committed, 2, 174, 0, 0, 0, [4]float64{0, 0, 595, 842})
}
