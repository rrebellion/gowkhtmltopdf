package layout

import (
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
	"github.com/rrebellion/gowkhtmltopdf/internal/html"
	"github.com/rrebellion/gowkhtmltopdf/internal/pdf"
)

// Continuation-page body rows under a repeated thead must stay grid-adjacent.
// A paint gap between the first and second body row shows up as a white seam
// (fixture-60 props 51/52 and 104/105).
func TestFixture60TheadContinuationRowsHaveNoPaintGap(t *testing.T) {
	t.Parallel()

	res, table, contentH := layoutFixture60(t)

	assertContinuationRowsHaveNoPaintGap(t, table, res, contentH)
}

func TestFixture60TheadRepeatsOnEveryContinuationPage(t *testing.T) {
	t.Parallel()

	res, table, contentH := layoutFixture60(t)
	headerPages := map[int]bool{}
	bodyPages := map[int]bool{}

	for _, op := range res.Ops {
		if op.Kind == OpText && op.Text == "Property" {
			headerPages[int(op.Y/contentH)] = true
		}
	}

	for _, row := range table.rows[table.headerRows:] {
		top := rowYBounds(row, res)
		if top >= 0 {
			bodyPages[int(top/contentH)] = true
		}
	}

	for page := range bodyPages {
		if page > 0 && !headerPages[page] {
			t.Errorf("continuation page %d has body rows but no repeated thead", page+1)
		}
	}
}

func layoutFixture60(t *testing.T) (*Result, *box, float64) {
	t.Helper()

	rootDir, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(filepath.Join(rootDir, "testdata/golden/fixture-60-implemented-props-a.html"))
	if err != nil {
		t.Fatal(err)
	}

	doc, err := html.Parse(string(raw))
	if err != nil {
		t.Fatal(err)
	}

	parsedSheet, err := css.Parse(extractStyleContent(doc))
	if err != nil {
		t.Fatal(err)
	}

	base := filepath.Join(rootDir, "testdata/golden")
	res, contentH := layoutFixture60Result(t, doc, parsedSheet, base)
	table := findFixture60Table(t, res)

	return res, table, contentH
}

func layoutFixture60Result(
	t *testing.T,
	doc *html.Node,
	parsedSheet *css.Stylesheet,
	base string,
) (*Result, float64) {
	t.Helper()

	margin := 12 * 72 / 25.4
	pageW, pageH := 595.28, 841.89
	contentW := pageW - 2*margin
	contentH := pageH - 2*margin

	res, err := Layout(doc, Options{
		Width: contentW, Height: contentH, Background: true, Media: "print", Zoom: 1,
		Sheets: []*css.Stylesheet{parsedSheet},
		Images: func(src string) ([]byte, error) {
			src = strings.TrimPrefix(src, "file://")
			if strings.HasPrefix(src, "data:") {
				return nil, os.ErrNotExist
			}

			if !filepath.IsAbs(src) {
				src = filepath.Join(base, src)
			}

			return os.ReadFile(src)
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	pdfDoc := pdf.NewDocument()

	if err := Paint(pdfDoc, res, PaintOptions{
		PageWidth: pageW, PageHeight: pageH,
		MarginTop: margin, MarginBottom: margin, MarginLeft: margin, MarginRight: margin,
	}); err != nil {
		t.Fatal(err)
	}

	return res, contentH
}

func findFixture60Table(t *testing.T, res *Result) *box {
	t.Helper()

	var table *box

	for _, b := range flowBoxList(res) {
		if b.kind == boxKindTable && len(b.rows) > 100 {
			table = b

			break
		}
	}

	if table == nil {
		t.Fatal("fixture-60 table not found")
	}

	return table
}

func assertContinuationRowsHaveNoPaintGap(t *testing.T, table *box, res *Result, contentH float64) {
	t.Helper()

	seen := map[int]bool{}

	for rowIdx := table.headerRows; rowIdx+1 < len(table.rows); rowIdx++ {
		top, bot, page, first := firstContinuationRowPage(table, res, rowIdx, contentH, seen)
		if !first {
			continue
		}

		assertNoPaintGap(t, table, res, rowIdx, page, top, bot, contentH)
	}

	if len(seen) < 3 {
		t.Fatalf("expected several continuation pages, got %d", len(seen))
	}
}

func firstContinuationRowPage(
	table *box,
	res *Result,
	rowIdx int,
	contentH float64,
	seen map[int]bool,
) (float64, float64, int, bool) {
	_, _, top, bot, ok := rowPaintBand(table.rows[rowIdx], res)
	if !ok {
		return 0, 0, 0, false
	}

	page := int(top / contentH)
	if page == 0 || seen[page] {
		return 0, 0, 0, false
	}

	seen[page] = true

	return top, bot, page, true
}

func assertNoPaintGap(
	t *testing.T,
	table *box,
	res *Result,
	rowIdx, page int,
	top, bot, contentH float64,
) {
	t.Helper()

	nextFirst, nextLast, nextTop, _, nextOK := rowPaintBand(table.rows[rowIdx+1], res)
	_ = nextFirst
	_ = nextLast

	if !nextOK {
		t.Fatalf("page %d: second body row has no paint band", page)
	}

	if int(nextTop/contentH) != page {
		return
	}

	gap := nextTop - bot
	if gap > 0.75 {
		t.Fatalf("page %d: paint gap %.3fpt between first body row %d and next (top=%.2f bot=%.2f nextTop=%.2f)",
			page, gap, rowIdx, top, bot, nextTop)
	}

	if gap < -0.75 {
		t.Fatalf("page %d: paint overlap %.3fpt between first body row %d and next", page, gap, rowIdx)
	}
}

func TestRowPaintBandPrefersVerticalRules(t *testing.T) {
	t.Parallel()

	res := &Result{
		Ops: []Op{
			{Kind: OpText, X: 10, Y: 100, H: 12, Text: "a"},
			{Kind: OpLine, X: 0, Y: 90, W: 0, H: 40},
			{Kind: OpLine, X: 50, Y: 90, W: 0, H: 40},
			{Kind: OpText, X: 10, Y: 105, H: 10, Text: "b"},
		},
	}
	cell := &box{
		opStart: 0, opEnd: 3, y: 100, height: 30,
	}
	row := []*box{cell}

	_, _, top, bot, ok := rowPaintBand(row, res)
	if !ok {
		t.Fatal("expected paint band")
	}

	if math.Abs(top-90) > 1e-9 || math.Abs(bot-130) > 1e-9 {
		t.Fatalf("paint band = [%.2f,%.2f], want [90,130] from verticals", top, bot)
	}
}

// The last body row before each continuation page must have a bottom seal.
// Row numbers are discovered from pagination, not pinned to old font metrics.
func TestFixture60PageBottomRowsAreSealed(t *testing.T) {
	t.Parallel()

	res, table, contentH := layoutFixture60(t)

	assertBottomRowsSealed(t, table, res, contentH)
}

func assertBottomRowsSealed(t *testing.T, table *box, res *Result, contentH float64) {
	t.Helper()

	checked := 0

	for rowIdx := table.headerRows; rowIdx+1 < len(table.rows); rowIdx++ {
		top := rowYBounds(table.rows[rowIdx], res)
		nextTop := rowYBounds(table.rows[rowIdx+1], res)

		if top < 0 || nextTop < 0 || int(top/contentH) == int(nextTop/contentH) {
			continue
		}

		assertBottomRowSealed(t, table, res, rowIdx, contentH)

		checked++
	}

	if checked == 0 {
		t.Fatal("fixture-60 has no page-ending body rows")
	}
}

func assertBottomRowSealed(t *testing.T, table *box, res *Result, rowIdx int, contentH float64) {
	t.Helper()

	bandFirst, bandLast, bandTop, bot, ok := rowPaintBand(table.rows[rowIdx], res)
	_ = bandFirst
	_ = bandLast

	if !ok {
		t.Fatalf("row %d: no paint band", rowIdx)
	}

	// A row's grid may be split at the physical page boundary.
	bot = math.Min(bot, float64(int(bandTop/contentH)+1)*contentH)
	if !hasFullWidthSeal(res, bot, table.x, table.x+table.w) {
		t.Fatalf("row %d: missing full-width bottom seal at y=%.2f", rowIdx, bot)
	}
}

func hasFullWidthSeal(res *Result, bot, left, right float64) bool {
	type interval struct{ left, right float64 }
	var spans []interval
	visitLineOps(res.Ops, func(paintOp Op) {
		if paintOp.Kind != OpLine || math.Abs(paintOp.H) > 0.01 || paintOp.W <= 0 {
			return
		}

		if math.Abs(paintOp.Y-bot) <= 1.0 {
			spans = append(spans, interval{paintOp.X, paintOp.X + paintOp.W})
		}
	})
	sort.Slice(spans, func(i, j int) bool { return spans[i].left < spans[j].left })
	// A collapsed grid can close the row with one segment per cell.
	// Require continuous coverage, not one long op or a sum with gaps.
	for _, span := range spans {
		if span.left > left+0.01 {
			return false
		}
		left = math.Max(left, span.right)

		if left >= right-0.01 {
			return true
		}
	}

	return false
}
