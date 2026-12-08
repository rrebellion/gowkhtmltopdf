//nolint:all
package layout

import (
	"sort"
	"strconv"
	"strings"

	"github.com/rrebellion/gowkhtmltopdf/internal/html"
)

func (e *engine) buildTable(node *html.Node, style ResolvedStyle, availW, posX, posY float64) *box {
	// flatten row groups into rows; count leading header-group rows
	rows, headerRows := e.collectTableRows(node)
	rows = stripEmptyTableRows(rows)
	headerRows = e.resolveHeaderRows(rows, headerRows)

	tableBox := &box{ //nolint:exhaustruct // intentional zero fields
		node: node, style: e.stylePtr(node), kind: boxKindTable, x: posX, y: posY, headerRows: headerRows,
	}
	if len(rows) == 0 {
		return tableBox
	}

	placed, nCols := placeTableCells(rows)
	if nCols == 0 {
		return tableBox
	}
	// Every placed cell is appended once before measuring rows. Reserve the
	// exact backing array so large tables do not retain geometric-growth
	// copies of their child pointers.
	tableBox.children = make([]*box, 0, len(placed)+1)

	fixedTable := style.TableLayout == positionFixed
	colW, colMin, colPct, colAbs, cellData := e.measureTableColumns(placed, nCols, fixedTable)
	if e.checkContext() {
		return tableBox
	}

	// table width
	// border-collapse: collapse suppresses the separate-border gap so colspan
	// header rows and body cells share edges instead of looking double-lined.
	spacingH := e.tableHSpacing(style)
	spacingV := e.tableVSpacing(style)
	chrome := spacingH*float64(nCols+1) +
		e.scalePt(style.BorderLeft.Width) + e.scalePt(style.BorderRight.Width) +
		e.scalePt(style.PaddingLeft) + e.scalePt(style.PaddingRight)

	tableHint := e.tableWidthHint(style, availW)

	capNode := e.tableCaptionNode(node)

	var capStyle *ResolvedStyle
	if capNode != nil {
		capStyle = e.stylePtr(capNode)
	}

	side := captionSideValue(style, capStyle)
	gridHint, gridAvail, captionW := e.sideCaptionGridBudget(capNode, capStyle, side, tableHint, availW)
	colW, gridW := sizeTableColumns(tableColumnEnv{
		colMin: colMin, colW: colW, colPct: colPct, colAbs: colAbs,
		chrome: chrome, availW: gridAvail, tableW: gridHint,
		fixed: fixedTable && gridHint >= 0,
	})
	tableBox.w = gridW

	gridX := posX
	if side == floatLeft && captionW > 0 {
		gridX = posX + captionW
	}

	tableY := posY

	if !captionSideHorizontal(side) && side != cssVerticalAlignBottom {
		if caption := e.attachCaption(tableBox, capNode, gridW, posX, posY); caption != nil {
			tableY = posY + caption.height
		}
	}

	e.layoutTableGrid(tableBox, style, rows, cellData, colW, spacingH, spacingV, nCols, gridX, tableY)
	e.placeTableCaption(tableBox, capNode, side, captionW, gridW, posX, posY)

	return tableBox
}

func (e *engine) layoutTableGrid(
	tableBox *box, style ResolvedStyle, rows [][]*html.Node, cellData [][]*box,
	colW []float64, spacingH, spacingV float64, nCols int, posX, tableY float64,
) {
	for _, cells := range cellData {
		tableBox.children = append(tableBox.children, cells...)
	}
	e.prepareCollapsedCellVerticalBorders(tableBox)
	padL := e.scalePt(style.PaddingLeft) + e.scalePt(style.BorderLeft.Width)
	rowHeights, rowTops, curY := e.measureTableRows(
		tableBox, rows, cellData, colW, spacingH, spacingV, nCols, posX, tableY, padL,
	)
	if e.checkContext() {
		return
	}

	tableBox.rows = cellData
	tableHeight := e.borderBoxBottom(style, curY)
	tableBox.height = tableY + tableHeight - tableBox.y

	if style.BGColor[3] > 0 && e.backgroundPaintEnabled(&style) {
		e.add(Op{ //nolint:exhaustruct // intentional zero fields
			Kind: OpFillRect, X: posX, Y: tableY, W: tableBox.w, H: tableHeight,
			R: style.BGColor[0], G: style.BGColor[1], B: style.BGColor[2], Alpha: style.BGColor[3],
		})
	}

	contentX, contentW := e.contentBox(posX, tableBox.w, &style)
	absCBFrame := e.pushAbsCBFrame(tableBox, style, contentX, contentW, tableY)
	e.emitTableCells(tableBox, style, posX, tableY, tableHeight, padL, colW, rowTops, rowHeights, cellData)
	e.finishAbsCBFrame(absCBFrame)
}

func (e *engine) attachCaption(tableBox *box, capNode *html.Node, tableW, posX, posY float64) *box {
	caption := e.buildCaptionAt(capNode, tableW, posX, posY)
	if caption == nil {
		return nil
	}

	tableBox.children = append(tableBox.children, caption)

	return caption
}

func captionSideValue(tableStyle ResolvedStyle, captionStyle *ResolvedStyle) string {
	raw := ""
	if tableStyle.CaptionSide != "" {
		raw = tableStyle.CaptionSide
	} else if captionStyle != nil {
		raw = captionStyle.CaptionSide
	}
	if raw == "" {
		return ""
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "block-start":
		return cssVerticalAlignTop
	case "block-end":
		return cssVerticalAlignBottom
	case "inline-start":
		return floatLeft
	case "inline-end":
		return floatRight
	default:
		return raw
	}
}

func captionSideHorizontal(side string) bool {
	return side == floatLeft || side == floatRight
}

func (e *engine) sideCaptionGridBudget(
	capNode *html.Node, capStyle *ResolvedStyle, side string, tableHint, availW float64,
) (float64, float64, float64) {
	gridHint, gridAvail := tableHint, availW
	if !captionSideHorizontal(side) || capNode == nil {
		return gridHint, gridAvail, 0
	}

	outer := tableHint
	if outer < 0 {
		outer = availW
	}

	captionW := e.sideCaptionUsedWidth(capNode, capStyle, outer)
	if captionW <= 0 {
		return gridHint, gridAvail, 0
	}

	if gridHint >= 0 {
		gridHint -= captionW
		if gridHint < 0 {
			gridHint = 0
		}
	}

	gridAvail -= captionW
	if gridAvail < 0 {
		gridAvail = 0
	}

	return gridHint, gridAvail, captionW
}

func (e *engine) sideCaptionUsedWidth(capNode *html.Node, capStyle *ResolvedStyle, outerW float64) float64 {
	if capNode == nil || outerW <= 0 {
		return 0
	}

	maxW := outerW * 0.4

	if capStyle != nil && capStyle.Width >= 0 {
		used := e.scalePt(capStyle.Width)
		if used > maxW {
			return maxW
		}

		return used
	}

	st := initialStyle()
	if capStyle != nil {
		st = *capStyle
	}

	_, maxC := e.measureCellMinMax(capNode, st)
	if maxC > maxW {
		return maxW
	}

	return maxC
}

func (e *engine) placeTableCaption(
	tableBox *box, capNode *html.Node, side string, captionW, gridW, posX, posY float64,
) {
	switch {
	case side == cssVerticalAlignBottom:
		if caption := e.attachCaption(tableBox, capNode, tableBox.w, posX, posY+tableBox.height); caption != nil {
			tableBox.height += caption.height
		}
	case captionSideHorizontal(side) && captionW > 0:
		capX := posX
		if side == floatRight {
			capX = posX + gridW
		}

		caption := e.attachCaption(tableBox, capNode, captionW, capX, posY)
		if caption == nil {
			return
		}

		tableBox.w = gridW + captionW
		if caption.height > tableBox.height {
			tableBox.height = caption.height
		}
	}
}

func (e *engine) tableCaptionNode(node *html.Node) *html.Node {
	for _, child := range node.Children {
		if child.Type != html.ElementNode {
			continue
		}

		style := e.stylePtr(child)
		if style.Display != cssDisplayNone &&
			(child.Name == htmlCaption || style.Display == displayTableCaption) {
			return child
		}
	}

	return nil
}

func (e *engine) buildCaptionAt(capNode *html.Node, width, posX, posY float64) *box {
	if capNode == nil {
		return nil
	}

	return e.build(capNode, width, posX, posY)
}

// tableHSpacing is the horizontal inter-cell gap: border-collapse suppresses it.
func (e *engine) tableHSpacing(st ResolvedStyle) float64 {
	if st.BorderCollapse == borderCollapseValue {
		return 0
	}

	return e.scalePt(st.BorderSpacing)
}

// tableVSpacing is the vertical inter-cell gap: border-collapse suppresses it.
func (e *engine) tableVSpacing(style ResolvedStyle) float64 {
	if style.BorderCollapse == borderCollapseValue {
		return 0
	}

	if style.BorderSpacingV != 0 {
		return e.scalePt(style.BorderSpacingV)
	}

	return e.scalePt(style.BorderSpacing)
}

// emitTableCells paints the cell backgrounds/borders and the collapsed grid
// row-by-row so a row's grid segments land in the same op index span as its
// cells (pagination moves them together).
//
//nolint:wsl // collapsed and separate border paths intentionally share one emitter
func (e *engine) emitTableCells(
	tableBox *box, sty ResolvedStyle, posX, posY, tableHeight, padL float64,
	colW, rowTops, rowHeights []float64, cellData [][]*box,
) {
	collapse := sty.BorderCollapse == borderCollapseValue
	// Separate borders: stroke the table box. Collapsed grids include the
	// outer perimeter — stroking both doubles the outer edge and leaves the
	// table chrome behind when only cell ops shift across pages.
	if !collapse {
		e.emitBorders(sty, posX, posY, tableBox.w, tableHeight)
	}

	lastNonEmpty := lastNonEmptyRow(rowHeights)

	if collapse {
		// Column boundaries are the same for every row; compute once instead
		// of reallocating nCols+1 floats per row inside emitCollapsedRowGrid.
		xList := gridColumnEdges(posX+padL, colW)

		poll := newCtxPoll(e.ctx)
		for rowIdx, cells := range cellData {
			if poll.poll() {
				e.err = poll.err

				return
			}

			for _, cell := range cells {
				// Skip paint for collapsed empty rows (h≈0); content was
				// ink-less and would only re-inflate phantom bands.
				if cell.height > 0.01 {
					e.emitCell(cell, true)
				}
			}
			e.alignTableRowCellBaselines(cells)

			if rowHeights[rowIdx] > 0.01 {
				e.emitCollapsedRowGrid(tableBox, rowIdx, rowIdx == lastNonEmpty, xList, rowTops, rowHeights)
			}
		}

		return
	}

	for _, cell := range tableBox.children {
		if cell.kind != boxKindCell {
			continue
		}
		if cell.height > 0.01 {
			e.emitCell(cell, false)
		}
	}
	for _, cells := range cellData {
		shifted, shift := e.alignTableRowCellBaselines(cells)
		e.alignFixedAnonymousRowDecorations(tableBox, cells, shifted, shift)
	}
}

// alignTableRowCellBaselines aligns each default/baseline cell's first
// in-flow baseline to the row baseline. Explicit top/middle/bottom alignment
// remains handled by cellVerticalAlignOffset. The returned cell and delta
// identify the largest content translation for fixed-row decoration repair.
func (e *engine) alignTableRowCellBaselines(cells []*box) (*box, float64) {
	rowBaseline := 0.0
	for _, cell := range cells {
		if cell == nil || cell.style.VerticalAlign == cssVerticalAlignTop ||
			cell.style.VerticalAlign == cssVerticalAlignMiddle ||
			cell.style.VerticalAlign == cssVerticalAlignBottom {
			continue
		}
		if baseline := tableCellContentBaseline(cell); baseline > rowBaseline {
			rowBaseline = baseline
		}
	}
	if rowBaseline == 0 {
		return nil, 0
	}

	rowShift := 0.0
	var shifted *box
	for _, cell := range cells {
		if cell == nil || cell.contentOpEnd < cell.contentOpStart ||
			cell.style.VerticalAlign == cssVerticalAlignTop ||
			cell.style.VerticalAlign == cssVerticalAlignMiddle ||
			cell.style.VerticalAlign == cssVerticalAlignBottom {
			continue
		}
		baseline := tableCellContentBaseline(cell)
		if baseline <= 0 || baseline >= rowBaseline {
			continue
		}
		delta := rowBaseline - baseline
		if delta > rowShift {
			shifted, rowShift = cell, delta
		}
		for i := cell.contentOpStart; i <= cell.contentOpEnd && i < len(e.ops); i++ {
			op := e.ops[i]
			if op.Fixed ||
				(op.Positioned && !e.tableCellHasPositionedAncestor(cell) && !tableCellOpHasStaticAbsolute(cell, i)) ||
				(tableCellHasOutOfFlowOp(cell, i) && !tableCellOpHasStaticAbsolute(cell, i)) {
				continue
			}
			shiftOpY(&e.ops[i], delta)
		}
		for _, child := range cell.children {
			shiftTableCellDescendantGeometry(child, delta)
		}
		if cell.firstBaseline > 0 {
			cell.firstBaseline += delta
		}
		if cell.lastBaseline > 0 {
			cell.lastBaseline += delta
		}
	}

	return shifted, rowShift
}

func (e *engine) tableCellHasPositionedAncestor(cell *box) bool {
	if cell == nil || cell.node == nil {
		return false
	}
	for node := cell.node.Parent; node != nil; node = node.Parent {
		style := e.stylePtr(node)
		if style != nil && (style.Position == positionAbsolute || style.Position == positionFixed) {
			return true
		}
	}

	return false
}

func tableCellHasOutOfFlowOp(cell *box, opIndex int) bool {
	var visit func(*box) bool
	visit = func(boxNode *box) bool {
		for _, child := range boxNode.children {
			if child == nil {
				continue
			}
			if child.style != nil &&
				(child.style.Position == positionAbsolute || child.style.Position == positionFixed) &&
				child.opStart <= opIndex && opIndex <= child.opEnd {
				return true
			}
			if visit(child) {
				return true
			}
		}

		return false
	}

	return cell != nil && visit(cell)
}

func shiftTableCellDescendantGeometry(boxNode *box, deltaY float64) {
	if boxNode == nil {
		return
	}
	if boxNode.style != nil &&
		(boxNode.style.Position == positionAbsolute || boxNode.style.Position == positionFixed) {
		if boxNode.style.Position == positionFixed || !boxNode.style.TopAuto || !boxNode.style.BottomAuto {
			return
		}
	}
	boxNode.y += deltaY
	if boxNode.firstBaseline > 0 {
		boxNode.firstBaseline += deltaY
	}
	if boxNode.lastBaseline > 0 {
		boxNode.lastBaseline += deltaY
	}
	for _, child := range boxNode.children {
		shiftTableCellDescendantGeometry(child, deltaY)
	}
}

func tableCellOpHasStaticAbsolute(cell *box, opIndex int) bool {
	var visit func(*box) bool
	visit = func(boxNode *box) bool {
		for _, child := range boxNode.children {
			if child == nil {
				continue
			}
			if child.style != nil && child.style.Position == positionAbsolute &&
				child.style.TopAuto && child.style.BottomAuto &&
				child.opStart <= opIndex && opIndex <= child.opEnd {
				return true
			}
			if visit(child) {
				return true
			}
		}
		return false
	}

	return visit(cell)
}

func tableCellContentBaseline(cell *box) float64 {
	if cell.firstBaseline > 0 {
		return cell.firstBaseline
	}
	for _, child := range cell.children {
		if child == nil {
			continue
		}
		if child.style != nil && (child.style.Display == cssDisplayInlineBlock || child.style.Display == displayInlineFlex) {
			if child.lastBaseline > 0 {
				return child.lastBaseline
			}
		}
		if child.firstBaseline > 0 {
			return child.firstBaseline
		}
		if baseline := tableCellDescendantBaseline(child); baseline > 0 {
			return baseline
		}
	}
	return 0
}

func tableCellDescendantBaseline(boxNode *box) float64 {
	if boxNode == nil {
		return 0
	}
	if boxNode.lastBaseline > 0 && boxNode.style != nil &&
		(boxNode.style.Display == cssDisplayInlineBlock || boxNode.style.Display == displayInlineFlex) {
		return boxNode.lastBaseline
	}
	if boxNode.firstBaseline > 0 {
		return boxNode.firstBaseline
	}
	for _, child := range boxNode.children {
		if baseline := tableCellDescendantBaseline(child); baseline > 0 {
			return baseline
		}
	}
	return 0
}

// tcell is one placed table cell: its source node, grid position and spans.
type tcell struct {
	node         *html.Node
	row, col     int
	cSpan, rSpan int
}

// collectTableRows flattens row groups into rows and counts leading
// header-group rows.
func (e *engine) collectTableRows(node *html.Node) ([][]*html.Node, int) {
	var rows [][]*html.Node

	headerRows := 0

	var collect func(n *html.Node, inHeader bool)
	collect = func(n *html.Node, inHeader bool) {
		var implicitCells []*html.Node
		flushImplicitRow := func() {
			if len(implicitCells) == 0 {
				return
			}

			rows = append(rows, implicitCells)
			implicitCells = nil
		}

		for _, child := range n.Children {
			if child.Type != html.ElementNode {
				continue
			}

			cstate := e.stylePtr(child)
			if cstate.Display == cssDisplayNone || cstate.Visibility == borderCollapseValue {
				continue
			}

			if cstate.Display == displayTableCell ||
				child.Name == "td" || child.Name == "th" ||
				legacyFlexTablePart(child, cstate, "td") ||
				legacyFlexTablePart(child, cstate, "th") {
				// WebKit's HTML tree builder inserts an implicit <tr> around
				// direct table cells. The lightweight parser preserves the
				// source tree, so collect those cells as one anonymous row.
				implicitCells = append(implicitCells, child)

				continue
			}

			flushImplicitRow()

			switch {
			case cstate.Display == displayTableRow || child.Name == "tr" || legacyFlexTablePart(child, cstate, "tr"):
				cells := rowCellNodes(child, e)
				if len(cells) > 0 {
					rows = append(rows, cells)
				}

				if inHeader {
					headerRows++
				}
			case cstate.Display == displayHeaderGroup:
				collect(child, true)
			case child.Name == "thead":
				collect(child, e.opts.Media != "print")
			case cstate.Display == displayFooterGroup:
				collect(child, false)
			case child.Name == "tfoot":
				collect(child, false)
			case child.Name == "tbody":
				collect(child, false)
			case strings.HasSuffix(cstate.Display, "row-group"):
				collect(child, false)
			}
		}

		flushImplicitRow()
	}
	collect(node, false)

	return rows, headerRows
}

// rowCellNodes returns the table-cell children of a <tr>.
func rowCellNodes(tr *html.Node, e *engine) []*html.Node {
	cells := make([]*html.Node, 0, len(tr.Children))

	for _, cell := range tr.Children {
		if cell.Type == html.ElementNode {
			cellStyle := e.stylePtr(cell)
			if cellStyle.Display == displayTableCell || cell.Name == "td" || cell.Name == "th" ||
				legacyFlexTablePart(cell, cellStyle, "td") ||
				legacyFlexTablePart(cell, cellStyle, "th") {
				cells = append(cells, cell)
			}
		}
	}

	return cells
}

// resolveHeaderRows keeps declared header groups for print. Other media retain
// the historical fallback that infers a header from a leading band of th cells.
func (e *engine) resolveHeaderRows(rows [][]*html.Node, headerRows int) int {
	if headerRows > len(rows) {
		headerRows = len(rows)
	}
	// In print media only a table-header-group repeats. A th in tbody is
	// a header cell, not a request to clone the whole row on every page.
	// Keep the historical inferred-header policy for other media.
	if e.opts.Media == "print" {
		return headerRows
	}
	// If thead contributed only empty rows, fall through to leading-th.
	if headerRows > 0 {
		// Verify leading rows still look like headers (all th); otherwise
		// the count was empty-thead noise.
		if countLeadingTHRows(rows[:headerRows]) != headerRows {
			headerRows = 0
		}
	}

	// Tables without <thead> often still use a leading row of <th> cells as
	// column headers (common HTML pattern). Treat consecutive leading all-th
	// rows as repeating headers for multi-page tables — generic, not site CSS.
	if headerRows == 0 {
		headerRows = countLeadingTHRows(rows)
	}

	return headerRows
}

// placeTableCells assigns each cell a column index honoring rowspan holes and
// discovers the column count. Returns the placed cells and nCols.
func placeTableCells(rows [][]*html.Node) ([]tcell, int) {
	placed := make([]tcell, 0, tableCellCount(rows))

	nRows := len(rows)
	occupied := make([][]int, nRows) // per-row remaining coverage counts
	nCols := 0

	var rowCols int

	for rowI, runic := range rows {
		if occupied[rowI] == nil {
			occupied[rowI] = make([]int, nCols)
		}

		placed, rowCols = placeRowCells(occupied, rowI, runic, nRows, placed)

		if rowCols > nCols {
			nCols = rowCols
		}

		if len(occupied[rowI]) > nCols {
			nCols = len(occupied[rowI])
		}
	}

	// Normalize occupied rows to nCols.
	for ri := range occupied {
		for len(occupied[ri]) < nCols {
			occupied[ri] = append(occupied[ri], 0)
		}
	}

	return placed, nCols
}

func tableCellCount(rows [][]*html.Node) int {
	count := 0
	for _, row := range rows {
		count += len(row)
	}

	return count
}

// placeRowCells assigns one row's cells to columns, honoring rowspan holes.
func placeRowCells(
	occupied [][]int,
	rowI int,
	runic []*html.Node,
	nRows int,
	placed []tcell,
) ([]tcell, int) {
	nCols := 0
	cidx := 0

	for _, cellNode := range runic {
		cstate, rowS := colSpan(cellNode), cellRowSpan(cellNode)
		if cstate < 1 {
			cstate = 1
		}

		if rowS < 1 {
			rowS = 1
		}

		for cidx < len(occupied[rowI]) && occupied[rowI][cidx] > 0 {
			cidx++
		}

		for len(occupied[rowI]) < cidx+cstate {
			occupied[rowI] = append(occupied[rowI], 0)
		}

		for k := range cstate {
			occupied[rowI][cidx+k] = rowS // covered for rs rows including this one
		}

		markRowspanCoverage(occupied, rowI, cidx, cstate, rowS, nRows)

		placed = append(placed, tcell{node: cellNode, row: rowI, col: cidx, cSpan: cstate, rSpan: rowS})

		if end := cidx + cstate; end > nCols {
			nCols = end
		}

		cidx += cstate
	}

	return placed, nCols
}

// markRowspanCoverage records that a rowspan cell covers columns
// [cidx, cidx+cstate) for rowS rows below rowI.
func markRowspanCoverage(occupied [][]int, rowI, cidx, cstate, rowS, nRows int) {
	for rowR := 1; rowR < rowS && rowI+rowR < nRows; rowR++ {
		for len(occupied[rowI+rowR]) < cidx+cstate {
			occupied[rowI+rowR] = append(occupied[rowI+rowR], 0)
		}

		for k := range cstate {
			if occupied[rowI+rowR][cidx+k] < rowS-rowR {
				occupied[rowI+rowR][cidx+k] = rowS - rowR
			}
		}
	}
}

// measureTableColumns measures each cell's min/max-content width; colspan
// cells contribute their content width evenly across the spanned columns
// (min floor per col). Returns column hints and the per-row cell boxes.
func (e *engine) measureTableColumns(
	placed []tcell, nCols int, fixedTable bool,
) ([]float64, []float64, []float64, []float64, [][]*box) {
	colW := make([]float64, nCols)   // preferred = max-content
	colMin := make([]float64, nCols) // shrink floor = min-content
	colPct := make([]float64, nCols) // >=0 means width:% of table; -1 = auto
	colAbs := make([]float64, nCols) // >=0 means absolute width pt; -1 = auto

	for i := range colPct {
		colPct[i] = -1
		colAbs[i] = -1
	}
	e.applyColumnElementHints(placed, colPct, colAbs)

	nRows := 0
	for _, p := range placed {
		if p.row+1 > nRows {
			nRows = p.row + 1
		}
	}

	rowCounts := make([]int, nRows)
	for _, p := range placed {
		rowCounts[p.row]++
	}

	cellData := make([][]*box, nRows)
	for i := range cellData {
		cellData[i] = make([]*box, 0, rowCounts[i])
	}

	type spanConstraint struct {
		cell *box
		page tcell
	}

	var spanConstraints []spanConstraint
	poll := newCtxPoll(e.ctx)
	for _, page := range placed {
		if poll.poll() {
			e.err = poll.err

			return nil, nil, nil, nil, nil
		}

		cell := e.buildCell(page.node, page.col, page.cSpan)
		cell.row, cell.rowSpan = page.row, page.rSpan
		cellData[page.row] = append(cellData[page.row], cell)
		cstate := e.styleVal(page.node)
		allowHint := !fixedTable || page.row == 0

		switch {
		case page.cSpan == 1:
			applySingleCellColumn(cell, cstate, colW, colMin, colPct, colAbs, page.col, e, allowHint)
		case page.cSpan > 1:
			spanConstraints = append(spanConstraints, spanConstraint{cell: cell, page: page})
		}
	}

	// Resolve shorter spans first, after single-column requirements are known.
	// Otherwise a wide span can claim width before narrower constraints have
	// established the columns they overlap, making the result DOM-order
	// dependent.
	sort.SliceStable(spanConstraints, func(i, j int) bool {
		return spanConstraints[i].page.cSpan < spanConstraints[j].page.cSpan
	})
	for _, constraint := range spanConstraints {
		distributeSpanColumns(constraint.cell, constraint.page, colW, colMin, nCols)
	}

	return colW, colMin, colPct, colAbs, cellData
}

func (e *engine) applyColumnElementHints(placed []tcell, colPct, colAbs []float64) {
	var table *html.Node
	for _, cell := range placed {
		if cell.node != nil {
			table = cell.node
			for table != nil && table.Name != displayTable {
				table = table.Parent
			}
			break
		}
	}
	if table == nil {
		return
	}

	col := 0
	for _, group := range table.Children {
		if group.Type != html.ElementNode {
			continue
		}
		switch group.Name {
		case "col":
			col = e.applyColumnHint(group, 1, col, colPct, colAbs)
		case htmlColgroup:
			directCols := false
			for _, child := range group.Children {
				if child.Type == html.ElementNode && child.Name == "col" {
					directCols = true
					col = e.applyColumnHint(child, columnSpan(child), col, colPct, colAbs)
				}
			}
			if !directCols {
				col = e.applyColumnHint(group, columnSpan(group), col, colPct, colAbs)
			}
		}
	}
}

func (e *engine) applyColumnHint(node *html.Node, span, start int, colPct, colAbs []float64) int {
	st := e.styleVal(node)
	if span < 1 {
		span = 1
	}
	for i := 0; i < span && start+i < len(colPct); i++ {
		switch {
		case st.WidthPercent >= 0 && colPct[start+i] < 0:
			colPct[start+i] = st.WidthPercent
		case st.Width >= 0 && colAbs[start+i] < 0:
			colAbs[start+i] = e.scalePt(st.Width)
		}
	}
	return start + span
}

func columnSpan(node *html.Node) int {
	span, err := strconv.Atoi(strings.TrimSpace(node.Attribute("span")))
	if err != nil || span < 1 {
		return 1
	}
	return span
}

// applySingleCellColumn folds one non-spanning cell's width contribution and
// width hints into its column.
func applySingleCellColumn(
	cell *box, cstate ResolvedStyle, colW, colMin, colPct, colAbs []float64, col int, eng *engine,
	allowHint bool,
) {
	if cell.contentW > colW[col] {
		colW[col] = cell.contentW
	}

	if cell.contentMin > colMin[col] {
		colMin[col] = cell.contentMin
	}

	if allowHint && cstate.WidthPercent >= 0 && colPct[col] < 0 {
		colPct[col] = cstate.WidthPercent
	}

	if allowHint && cstate.Width >= 0 && colAbs[col] < 0 {
		colAbs[col] = eng.scalePt(cstate.Width)
		if cstate.BoxSizing != borderBox {
			// A content-box cell width is the content width; the column must
			// also reserve the cell's horizontal padding and border.
			colAbs[col] += cstate.horizontalChrome(eng)
		}
	}
}

// distributeSpanColumns grows existing columns in proportion to their
// preferred widths. Equal shares would give a phantom width to an empty
// trailing column that exists only because another cell spans across it.
func distributeSpanColumns(cell *box, page tcell, colW, colMin []float64, nCols int) {
	end := min(page.col+page.cSpan, nCols)
	growSpannedColumns(colW, colW, page.col, end, cell.contentW)
	growSpannedColumns(colMin, colW, page.col, end, cell.contentMin)
}

func growSpannedColumns(widths, weights []float64, start, end int, required float64) {
	if end <= start {
		return
	}
	var used, weight float64
	for col := start; col < end; col++ {
		used += widths[col]
		weight += weights[col]
	}
	if required <= used {
		return
	}
	extra := required - used
	for col := start; col < end; col++ {
		share := 1 / float64(end-start)
		if weight > 0 {
			share = weights[col] / weight
		}
		widths[col] += extra * share
	}
}

// tableWidthHint resolves the definite table border-box width hint (-1 = auto).
func (e *engine) tableWidthHint(st ResolvedStyle, availW float64) float64 {
	var hint float64 = -1 // auto
	if st.WidthPercent >= 0 {
		hint = availW * st.WidthPercent / 100
	} else if st.Width >= 0 {
		hint = e.scalePt(st.Width)
		if hint > availW && availW > 0 {
			hint = availW
		}
	}

	return hint
}

// measureTableRows lays out every cell at its final column width and resolves
// row heights: single-row cells first, then rowspan growth, then final tops
// and cell heights. Returns rowHeights, rowTops and the content height.
func (e *engine) measureTableRows(
	tableBox *box, rows [][]*html.Node, cellData [][]*box, colW []float64,
	spacingH, spacingV float64, nCols int, posX, posY, padL float64,
) ([]float64, []float64, float64) {
	// rows stays for the layoutTable call contract; ink flags now live on the
	// cell boxes in cellData (recorded once at build time), so the row loop
	// below reads flags instead of re-walking each cell's subtree.
	_ = rows

	nRows := len(cellData)
	rowHeights := make([]float64, nRows)
	rowTops := make([]float64, nRows)
	curY := e.scalePt(tableBox.style.PaddingTop) + e.scalePt(tableBox.style.BorderTop.Width) + spacingV
	// Measure each cell at its final column width; row height from single-row
	// cells first. Rowspan cells enlarge the spanned rows afterward.
	// Rows with no local cells (rowspan holes) or only ink-less cells stay at
	// height 0 until rowspan growth — do not invent a 1pt phantom band.
	poll := newCtxPoll(e.ctx)
	for rowIdx, cells := range cellData {
		if poll.poll() {
			e.err = poll.err

			return rowHeights, rowTops, curY
		}

		marginTop, marginBottom := legacyFlexRowMargins()
		rowTops[rowIdx] = posY + curY + marginTop
		rowH := e.measureRowCells(cells, rowIdx, colW, spacingH, nCols, posX, padL, rowTops)
		// Collapse rows whose cells have no ink (only padding/borders of empty
		// th/td). Keep a hairline only when the row has cells that paint
		// borders in separate-border mode and measured some chrome — pure
		// empty content collapses to 0 so border-collapse grids do not draw
		// a phantom empty band above real headers.
		if rowH > 0 && rowCellsHaveNoInk(cells) {
			rowH = 0
		}

		rowHeights[rowIdx] = rowH

		if rowH > 0 || spacingV > 0 || marginTop > 0 || marginBottom > 0 {
			curY += marginTop + rowH + marginBottom + spacingV
		}
	}

	growRowspanRows(tableBox, nRows, rowHeights, spacingV)

	// Recompute tops and assign final cell heights after rowspan growth.
	curY = e.scalePt(tableBox.style.PaddingTop) + e.scalePt(tableBox.style.BorderTop.Width) + spacingV
	for rowIdx := range rowHeights {
		marginTop, marginBottom := legacyFlexRowMargins()
		rowTops[rowIdx] = posY + curY + marginTop
		curY += marginTop + rowHeights[rowIdx] + marginBottom + spacingV
	}

	assignFinalCellHeights(tableBox, nRows, rowHeights, rowTops, spacingV)

	return rowHeights, rowTops, curY
}

// legacyFlexRowMargins returns no margins because legacy WebKit keeps
// display:flex table rows in the table formatting context, where row margins
// do not create space between rows.
func legacyFlexRowMargins() (float64, float64) {
	return 0, 0
}

// measureRowCells sizes and measures the cells of one row at their final
// column widths, returning the row height (single-row cells only).
func (e *engine) measureRowCells(
	cells []*box, rowIdx int, colW []float64,
	spacing float64, nCols int, posX, padL float64, rowTops []float64,
) float64 {
	rowH := 0.0

	for _, cell := range cells {
		if cell.rowSpan < 1 {
			cell.rowSpan = 1
		}

		cellW := 0.0
		for k := 0; k < cell.span && cell.col+k < nCols; k++ {
			cellW += colW[cell.col+k]
		}

		cellW += spacing * float64(cell.span-1)
		cell.w = cellW
		cell.x = posX + padL + spacing

		for c := 0; c < cell.col && c < nCols; c++ {
			cell.x += colW[c] + spacing
		}

		cell.y = rowTops[rowIdx]
		e.measureCellHeight(cell, cellW)

		if cell.rowSpan == 1 && cell.contentH > rowH {
			rowH = cell.contentH
		}
	}

	return rowH
}

// growRowspanRows enlarges the spanned rows so rowspan cells fit their
// content across the whole band.
//
//nolint:wsl // table geometry guards intentionally stay adjacent to the scan
func growRowspanRows(tableBox *box, nRows int, rowHeights []float64, spacing float64) {
	var spanning []*box
	for _, cell := range tableBox.children {
		if cell.kind == boxKindCell && cell.rowSpan > 1 {
			spanning = append(spanning, cell)
		}
	}
	// A shorter span can enlarge a row inside a longer one. Resolve cells in
	// ending-row order so the longer span sees that growth before adding more.
	sort.SliceStable(spanning, func(i, j int) bool {
		return min(spanning[i].row+spanning[i].rowSpan, nRows) <
			min(spanning[j].row+spanning[j].rowSpan, nRows)
	})
	for _, cell := range spanning {
		start := cell.row
		if start < 0 {
			continue
		}

		end := start + cell.rowSpan
		if end > nRows {
			end = nRows
		}

		sum := 0.0
		for rowIdx := start; rowIdx < end; rowIdx++ {
			sum += rowHeights[rowIdx]
			if rowIdx+1 < end {
				sum += spacing
			}
		}

		if end > start && cell.contentH > sum {
			// WebKit resolves a spanning cell when its last row is reached.
			// Earlier row boundaries keep their content-driven positions.
			rowHeights[end-1] += cell.contentH - sum
		}
	}
}

// assignFinalCellHeights sets cell.y/height/rowBoxH from the resolved rows.
//
//nolint:wsl // table geometry guards intentionally stay adjacent to the scan
func assignFinalCellHeights(tb *box, nRows int, rowHeights, rowTops []float64, spacing float64) {
	for _, cell := range tb.children {
		if cell.kind != boxKindCell {
			continue
		}
		start := cell.row
		if start < 0 {
			continue
		}

		cell.y = rowTops[start]

		rs := cell.rowSpan
		if rs < 1 {
			rs = 1
		}

		end := start + rs
		if end > nRows {
			end = nRows
		}

		height := 0.0
		for ri := start; ri < end; ri++ {
			height += rowHeights[ri]
			if ri+1 < end {
				height += spacing
			}
		}

		cell.height = height
		cell.rowBoxH = rowHeights[start]
	}
}

// lastNonEmptyRow returns the index of the last row with nonzero height.
func lastNonEmptyRow(rowHeights []float64) int {
	last := -1

	for ri := range rowHeights {
		if rowHeights[ri] > 0.01 {
			last = ri
		}
	}

	return last
}

// emitCollapsedRowGrid strokes the shared border-collapse grid for one table
// row (top edge + verticals; bottom edge when lastRow). Ops are appended
// immediately after that row's cells and folded into the row's op range.
// xList holds the precomputed column boundary positions (shared across rows).
func (e *engine) emitCollapsedRowGrid(
	tableBox *box, rowIdx int, lastRow bool, xList []float64, rowTops, rowHeights []float64,
) {
	if rowIdx < 0 || rowIdx >= len(rowHeights) || rowHeights[rowIdx] <= 0.01 || len(xList) < 2 {
		return
	}

	nCols := len(xList) - 1

	yStart := rowTops[rowIdx]
	yEnd := yStart + rowHeights[rowIdx]
	gridStart := len(e.ops)
	// The row's top edge, verticals, and bottom edge become one OpGridRun in
	// emission order. Skip top segments under rowspan continuations so a
	// multi-row Year cell is not bisected mid-table;
	// paint.capTablePageBreaks re-seals full tops for page fragments where
	// those holes look open.
	stroke := &rowGridStroker{e: e, batch: true, segs: e.gridScratch[:0]}
	emitGridTopEdges(stroke, tableBox, rowIdx, xList, yStart)
	emitGridVerticals(stroke, tableBox, rowIdx, nCols, xList, yStart, yEnd)

	if lastRow {
		emitGridBottomEdges(stroke, tableBox, rowIdx, xList, yEnd)
	}

	e.gridScratch = stroke.segs
	e.addGridRun(stroke.segs)

	gridEnd := len(e.ops) - 1
	if gridEnd >= gridStart && rowIdx < len(tableBox.rows) {
		expandRowOpRange(tableBox.rows[rowIdx], gridStart, gridEnd)
	}
}

// gridColumnEdges returns the x positions of the nCols+1 column boundaries.
func gridColumnEdges(left float64, colW []float64) []float64 {
	nCols := len(colW)
	xList := make([]float64, nCols+1)
	xList[0] = left

	for i := range nCols {
		xList[i+1] = xList[i] + colW[i]
	}

	return xList
}

// emitGridTopEdges strokes the row's top edge, skipping rowspan
// continuations so a multi-row cell is not bisected mid-table.
func emitGridTopEdges(stroke *rowGridStroker, tableBox *box, rowIdx int, xList []float64, yStart float64) {
	groupTop, hasGroupTop := stroke.e.tableRowGroupTopBorder(tableBox, rowIdx)
	for cidx := range len(xList) - 1 {
		if rowIdx > 0 && rowspanCovers(tableBox, rowIdx-1, rowIdx, cidx) {
			continue
		}

		side, ok := horizontalTableBorder(tableBox, rowIdx, cidx)
		if hasGroupTop {
			// Cells win exact ties over row groups.
			side = resolveBorderConflict(groupTop, side)
			ok = borderVisible(side)
		}
		if ok {
			stroke.hline(xList[cidx], xList[cidx+1], yStart, side)
		}
	}
}

// emitGridVerticals strokes the row's vertical edges.
func emitGridVerticals(
	stroke *rowGridStroker, tableBox *box, rowIdx, nCols int, xList []float64, yStart, yEnd float64,
) {
	for cidx := 0; cidx <= nCols; cidx++ {
		if cidx > 0 && cidx < nCols && colspanCovers(tableBox, rowIdx, cidx-1, cidx) {
			continue
		}

		if side, ok := verticalTableBorder(tableBox, rowIdx, cidx); ok {
			stroke.vline(xList[cidx], yStart, yEnd, side)
		}
	}
}

// emitGridBottomEdges strokes the bottom edge of the last row.
func emitGridBottomEdges(stroke *rowGridStroker, tableBox *box, rowIdx int, xList []float64, yEnd float64) {
	for ci := range len(xList) - 1 {
		if side, ok := horizontalTableBorder(tableBox, rowIdx+1, ci); ok {
			stroke.hline(xList[ci], xList[ci+1], yEnd, side)
		}
	}
}

// rowGridStroker collects one collapsed row's vertical grid segments; when
// batch is false it appends line ops directly (horizontal top/bottom edges,
// which pagination treats per segment).
type rowGridStroker struct {
	e     *engine
	batch bool
	segs  []GridSeg
}

func (s *rowGridStroker) hline(x0, x1, yy float64, side border) {
	if x1-x0 <= 0 || !borderVisible(side) {
		return
	}

	if !s.batch {
		s.e.emitBorderLine(x0, yy, x1-x0, 0,
			s.e.scalePt(borderPaint(side)), side.Style, side.Color[0], side.Color[1], side.Color[2])

		return
	}

	s.segs = appendBorderLineSegments(s.segs, x0, yy, x1-x0, 0,
		s.e.scalePt(borderPaint(side)), side.Style, side.Color[0], side.Color[1], side.Color[2])
}

func (s *rowGridStroker) vline(xx, ya, yb float64, side border) {
	if yb-ya <= 0.01 || !borderVisible(side) {
		return
	}

	if !s.batch {
		s.e.emitBorderLine(xx, ya, 0, yb-ya,
			s.e.scalePt(borderPaint(side)), side.Style, side.Color[0], side.Color[1], side.Color[2])

		return
	}

	s.segs = appendBorderLineSegments(s.segs, xx, ya, 0, yb-ya,
		s.e.scalePt(borderPaint(side)), side.Style, side.Color[0], side.Color[1], side.Color[2])
}

func borderVisible(side border) bool {
	return side.Width > 0 && side.Style != cssDisplayNone
}

//nolint:mnd // CSS 2.1 border-style precedence ranking
func borderStyleRank(style string) int {
	switch style {
	case "double":
		return 5
	case solidKeyword:
		return 4
	case borderStyleDashed:
		return 3
	case borderStyleDotted:
		return 2
	case "ridge", "outset", "groove", "inset":
		return 1
	default:
		return 0
	}
}

func resolveBorderConflict(firstBorder, secondBorder border) border {
	if firstBorder.Style == overflowHidden || secondBorder.Style == overflowHidden {
		return border{Style: overflowHidden} //nolint:exhaustruct // intentional zero fields
	}

	firstVisible := borderVisible(firstBorder)
	secondVisible := borderVisible(secondBorder)

	if !firstVisible || !secondVisible {
		return resolveOneVisibleBorder(firstBorder, secondBorder, firstVisible, secondVisible)
	}

	if borderPaint(firstBorder) != borderPaint(secondBorder) {
		if borderPaint(firstBorder) > borderPaint(secondBorder) {
			return firstBorder
		}

		return secondBorder
	}

	rank1 := borderStyleRank(firstBorder.Style)
	rank2 := borderStyleRank(secondBorder.Style)

	if rank1 != rank2 {
		if rank1 > rank2 {
			return firstBorder
		}

		return secondBorder
	}

	return secondBorder
}

func resolveOneVisibleBorder(firstBorder, secondBorder border, firstVisible, secondVisible bool) border {
	if !firstVisible && !secondVisible {
		return border{} //nolint:exhaustruct // intentional zero fields
	}

	if !firstVisible {
		return secondBorder
	}

	return firstBorder
}

//nolint:cyclop,dupl // horizontal and vertical border scanning are symmetric axis routines
func horizontalTableBorder(tableBox *box, boundary, col int) (border, bool) {
	var (
		best             border
		bestFromUpperRow bool
		found            bool
	)

	for _, cell := range tableBox.children {
		if cell.kind != boxKindCell {
			continue
		}

		if cell.col > col || cell.col+cell.span <= col {
			continue
		}

		if cell.row == boundary && borderVisible(cell.style.BorderTop) {
			if !found {
				best = cell.style.BorderTop
				bestFromUpperRow = false
				found = true
			} else {
				best, bestFromUpperRow = resolveHorizontalBorderConflict(
					best, bestFromUpperRow, cell.style.BorderTop, false,
				)
			}
		}

		if cell.row+cell.rowSpan == boundary && borderVisible(cell.style.BorderBottom) {
			if !found {
				best = cell.style.BorderBottom
				bestFromUpperRow = true
				found = true
			} else {
				best, bestFromUpperRow = resolveHorizontalBorderConflict(
					best, bestFromUpperRow, cell.style.BorderBottom, true,
				)
			}
		}
	}

	return best, found && borderVisible(best)
}

// resolveHorizontalBorderConflict keeps the upper row's bottom edge on an
// otherwise exact tie, rather than letting row traversal order decide.
func resolveHorizontalBorderConflict(
	current border, currentFromUpperRow bool, candidate border, candidateFromUpperRow bool,
) (border, bool) {
	resolved := resolveBorderConflict(current, candidate)
	if borderPaint(current) == borderPaint(candidate) && current.Style == candidate.Style {
		if currentFromUpperRow {
			return current, true
		}
		if candidateFromUpperRow {
			return candidate, true
		}
	}

	if resolved == current {
		return current, currentFromUpperRow
	}

	return resolved, candidateFromUpperRow
}

//nolint:cyclop,dupl // horizontal and vertical border scanning are symmetric axis routines
func verticalTableBorder(tableBox *box, row, boundary int) (border, bool) {
	var (
		best  border
		found bool
	)

	for _, cell := range tableBox.children {
		if cell.kind != boxKindCell {
			continue
		}

		if cell.row > row || cell.row+cell.rowSpan <= row {
			continue
		}

		if cell.col == boundary && borderVisible(cell.style.BorderLeft) {
			if !found {
				best = cell.style.BorderLeft
				found = true
			} else {
				best = resolveBorderConflict(best, cell.style.BorderLeft)
			}
		}

		if cell.col+cell.span == boundary && borderVisible(cell.style.BorderRight) {
			if !found {
				best = cell.style.BorderRight
				found = true
			} else {
				best = resolveBorderConflict(best, cell.style.BorderRight)
			}
		}
	}

	return best, found && borderVisible(best)
}

// expandRowOpRange includes [start,end] paint ops in every cell of the row so
// pagination shifts that use the row's op span also move the collapsed grid.
func expandRowOpRange(row []*box, start, end int) {
	if start > end || len(row) == 0 {
		return
	}

	for _, cell := range row {
		if cell == nil {
			continue
		}

		if cell.opStart > cell.opEnd {
			// Cell emitted nothing (empty); claim the grid ops alone.
			cell.opStart, cell.opEnd = start, end

			continue
		}

		if start < cell.opStart {
			cell.opStart = start
		}

		if end > cell.opEnd {
			cell.opEnd = end
		}
	}
}

// rowspanCovers reports whether some cell occupies column ci across the
// boundary between row above and row below (so the horizontal rule is omitted).
//
//nolint:wsl // table coverage predicates are intentionally sequential
func rowspanCovers(tb *box, above, below, cidx int) bool {
	for _, cell := range tb.children {
		if cell.kind != boxKindCell {
			continue
		}
		if cell.rowSpan <= 1 {
			continue
		}

		start := cell.row
		if start < 0 {
			continue
		}

		if start <= above && start+cell.rowSpan > below &&
			cell.col <= cidx && cell.col+cell.span > cidx {
			return true
		}
	}

	return false
}

func colspanCovers(tableBox *box, rowIdx, leftCol, rightCol int) bool {
	if rowIdx < 0 || rowIdx >= len(tableBox.rows) {
		return false
	}

	for _, cell := range tableBox.rows[rowIdx] {
		if cell.span > 1 && cell.col <= leftCol && cell.col+cell.span > rightCol {
			return true
		}
	}

	// Rowspan continuation rows have no local cell — find covering cell.
	return rowspanCellCovers(tableBox, rowIdx, leftCol, rightCol)
}

// rowspanCellCovers reports whether a rowspan>1 cell whose vertical range
// includes ri spans columns (leftCol, rightCol).
//
//nolint:wsl // table coverage predicates are intentionally sequential
func rowspanCellCovers(tableBox *box, rowIdx, leftCol, rightCol int) bool {
	for _, cell := range tableBox.children {
		if cell.kind != boxKindCell {
			continue
		}
		start := cell.row
		if start < 0 {
			continue
		}

		rs := cell.rowSpan
		if rs < 1 {
			rs = 1
		}

		if start <= rowIdx && start+rs > rowIdx &&
			cell.span > 1 && cell.col <= leftCol && cell.col+cell.span > rightCol {
			return true
		}
	}

	return false
}

// buildCell measures a table cell's min/max-content width (no ops emitted).
// Height is not final here: layoutCell must run again with the real column
// width after column sizing, or narrow max-content widths force false wraps
// and inflate row heights (empty bands under single-line cell text).
func (e *engine) buildCell(node *html.Node, col, span int) *box {
	cellStyle := e.stylePtr(node)
	cellBox := &box{ //nolint:exhaustruct // intentional zero fields
		node:   node,
		style:  cellStyle,
		kind:   boxKindCell,
		col:    col,
		span:   span,
		hasInk: nodeHasTableInk(node),
	}
	cellBox.contentMin, cellBox.contentW = e.measureCellMinMax(node, *cellStyle)

	return cellBox
}

// measureCellHeight lays out the cell at width (border-box) without emitting
// paint ops, and stores the result on b.contentH.
func (e *engine) measureCellHeight(boxNode *box, width float64) {
	was := e.noEmit
	e.noEmit = true
	// Preserve the caller's noEmit flag. Nested tables call this during an
	// outer measure pass; restoring false mid-measure leaked ops at wrong
	// positions (fixture-10 nested table borders/text).
	boxNode.contentH = e.layoutCell(boxNode.node, cellVerticalBorderStyle(boxNode), width)
	// CSS margins belong to the cell's in-flow child positioning, not to the
	// cell's own border box. layoutCell already accounts for the child's
	// collapsed margins in its flow cursor; do not let the cell's outer
	// vertical margins inflate the table row a second time.
	e.noEmit = was
}

// cellBG returns the background to paint for a cell: the cell's own color,
// or the parent table-row's background when the cell is transparent (CSS
// does not inherit background, but row backgrounds show through empty
// cells in browsers — required for tr.good / tr.warn / tr.bad).
func (e *engine) cellBG(cell *box) (float64, float64, float64, float64, bool) {
	style := cell.style
	if style.BGColor[3] > 0 {
		return style.BGColor[0], style.BGColor[1], style.BGColor[2], style.BGColor[3], true
	}

	if cell.node != nil && cell.node.Parent != nil {
		ps := e.stylePtr(cell.node.Parent)
		if (ps.Display == displayTableRow || legacyFlexTablePart(cell.node.Parent, ps, "tr")) &&
			ps.BGColor[3] > 0 {
			return ps.BGColor[0], ps.BGColor[1], ps.BGColor[2], ps.BGColor[3], true
		}
	}

	return 0, 0, 0, 0, false
}

// emitCell paints a placed cell's background, borders and content.
// skipBorders is set for border-collapse tables whose grid is stroked once
// by the parent table (avoids doubled/gapped per-cell edges).
func (e *engine) emitCell(cell *box, skipBorders bool) {
	sty := cellVerticalBorderStyle(cell)
	start := len(e.ops)

	hideEmpty := isEmptyCellHidden(e, cell, sty)

	if e.backgroundPaintEnabled(&sty) && !hideEmpty {
		if r, g, bl, a, ok := e.cellBG(cell); ok {
			e.add(Op{ //nolint:exhaustruct // intentional zero fields
				Kind: OpFillRect, X: cell.x, Y: cell.y, W: cell.w, H: cell.height,
				R: r, G: g, B: bl, Alpha: a,
			})
		}
	}

	if !skipBorders && !hideEmpty {
		e.emitBorders(sty, cell.x, cell.y, cell.w, cell.height)
	}

	contentStart := len(e.ops)
	curX, contentW := e.legacyFlexCellContentBox(cell.node, &sty, cell.x, cell.w)
	curY := cell.y + e.scalePt(sty.PaddingTop) + e.scalePt(sty.BorderTop.Width)
	curY = cellVerticalAlignOffset(cell, curY)
	// flowChildren advances cy; cell content is rooted at absolute canvas y
	// (pass y=0, contentX=cx, cy=content top) so floats pack inside the cell
	// BFC. Pass the cell as parent so float/block children attach for tests.
	oldMax := e.imgMaxW

	if contentW > 0 {
		e.imgMaxW = contentW
	}

	enclose := e.pushBFCFloats(sty, curX, contentW)
	absCBFrame := e.pushAbsCBFrame(cell, sty, curX, contentW, cell.y)
	_ = e.flowChildren(cell, cell.node.Children, sty, contentW, curX, 0, curY)
	e.finishAbsCBFrame(absCBFrame)
	cell.contentOpStart = contentStart
	cell.contentOpEnd = len(e.ops) - 1

	if enclose && e.bfcFloats != nil {
		// Cell border box already sized; floats are clipped to the cell BFC.
		_ = e.bfcFloats.extentCy(0, curY)
	}

	e.popBFCFloats(enclose)

	e.imgMaxW = oldMax
	// Clip background-image layers to the cell padding box. Clipping all
	// content chopped box-shadow / borders that intentionally paint outside
	// the padding edge (fixture-60 row 14 truncation). Transformed ink is
	// clipped to the border box so rotate/translate cannot cross into the
	// neighboring column (fixture-60 -webkit-transform effect cell).
	pad := e.paddingBoxRect(cell.x, cell.y, cell.w, cell.height, sty)
	cellClip := clipRect{x: cell.x, y: cell.y, w: cell.w, h: cell.height}

	for i := contentStart; i < len(e.ops); i++ {
		if e.ops[i].IsBackground {
			clipPaintOp(&e.ops[i], pad)
		}
		if e.ops[i].XformSet {
			clipPaintOp(&e.ops[i], cellClip)
		}
	}

	cell.opStart, cell.opEnd = start, len(e.ops)-1
}

// cellVerticalAlignOffset shifts the content origin within the row box for
// vertical-align middle/bottom table cells.
func cellVerticalAlignOffset(cell *box, curY float64) float64 {
	extra := cell.height - cell.contentH
	if extra <= 0 {
		return curY
	}

	switch cell.style.VerticalAlign {
	case cssVerticalAlignMiddle:
		return curY + extra/2
	case cssVerticalAlignBottom:
		return curY + extra
	default:
		return curY
	}
}

func isEmptyTableCell(cell *box) bool {
	if cell == nil {
		return false
	}
	if cell.hasInk {
		return false
	}
	if cell.node != nil && len(cell.node.Children) == 0 {
		return true
	}
	if cell.contentH < 0.5 {
		return true
	}
	return !cell.hasInk
}

func isEmptyCellHidden(e *engine, cell *box, sty ResolvedStyle) bool {
	if cell == nil || e == nil {
		return false
	}
	isEmpty := isEmptyTableCell(cell)
	if !isEmpty {
		return false
	}
	if sty.EmptyCells == "hide" {
		return true
	}
	if sty.EmptyCells == "show" {
		return false
	}
	if cell.node != nil {
		for n := cell.node.Parent; n != nil; n = n.Parent {
			if n.Name == "table" {
				if ts := e.stylePtr(n); ts != nil && ts.EmptyCells == "hide" {
					return true
				}
				break
			}
		}
	}
	return false
}
