package layout

import "github.com/rrebellion/gowkhtmltopdf/internal/html"

// box is one laid-out box.
type box struct {
	node *html.Node
	// style points at the shared cascade ResolvedStyle (engine.styles).
	// Using a pointer avoids embedding ~1.3KB of style into every box; table
	// cells dominate box count on multi-page reports.
	style     *ResolvedStyle
	x, y      float64 // border-box top-left
	w, height float64 // border-box size
	// outlineInflate is the scaled distance from the border box to the
	// outline stroke centerline (0 when no outline paints). Stamped where
	// outline ops are emitted so paint-time ownership checks need no engine
	// scale (opOwnedBy).
	outlineInflate float64
	kind           boxKind
	// packed flags - keep together to avoid padding.
	paginationShifted bool // row was moved by a table pagination fixpoint
	hasInk            bool // cell has non-whitespace ink (see nodeHasTableInk)
	sticky            bool
	stickyTopSet      bool
	stickyRightSet    bool
	stickyBottomSet   bool
	stickyLeftSet     bool
	// opStart/opEnd bound the inclusive range of e.ops indices that this
	// box's subtree emitted. opEnd < opStart means the box emitted nothing
	// (e.g. boxes built during a noEmit measure pass).
	opStart, opEnd               int
	contentOpStart, contentOpEnd int
	children                     []*box
	flowIndex                    int // transient index in Result.boxes during pagination
	firstBaseline                float64
	lastBaseline                 float64
	// table cells
	col, span                     int
	row                           int // owning table row index, set once at placement
	rowSpan                       int // vertical span (default 1) for <td rowspan>
	rowMarginTop, rowMarginBottom float64
	// Nil for separate borders; otherwise unscaled top/bottom half widths.
	collapsedVerticalBorders *[2]float64
	// rowBoxH is the height of the cell's starting row only. For rowspan>1,
	// h covers the full span (background/borders) while rowBoxH is what
	// rowsIntact uses so bottom-edge paint ops do not make the first row
	// look multi-page.
	rowBoxH    float64
	contentW   float64 // max-content border-box (preferred column contribution)
	contentMin float64 // min-content border-box (shrink floor)
	contentH   float64
	// rows[i] holds the cell boxes of table row i, in document order. The
	// row's op range is from rows[i][0].opStart to rows[i][len-1].opEnd.
	rows [][]*box
	// headerRows is the number of leading rows that came from <thead> /
	// table-header-group (for repeating headers across pages).
	headerRows int
	// sticky: print-scoped position:sticky (see sticky.go). Insets are scaled
	// points; cb* is filled at pagination time from the parent box.
	// stickyPort is the nearest overflow:auto|scroll|hidden|clip ancestor
	// (scrollport at offset 0); nil means page content box is the scrollport.
	stickyID                 int
	stickyTop, stickyRight   float64
	stickyBottom, stickyLeft float64
	stickyPort               *box
	cbX, cbY, cbW, cbH       float64
	// replaced image (nil when missing/failed); shared decode via resolveImage.
	img *imageRef
}
