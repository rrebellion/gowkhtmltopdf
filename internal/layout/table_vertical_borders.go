package layout

// prepareCollapsedCellVerticalBorders gives each cell half of the winning
// shared border above and below it. The original styles retain the full
// borders for conflict resolution and grid paint.
func (e *engine) prepareCollapsedCellVerticalBorders(table *box) {
	if table.style.BorderCollapse != borderCollapseValue {
		return
	}

	for _, cell := range table.children {
		if e.checkContext() {
			return
		}

		if cell.kind != boxKindCell {
			continue
		}
		top := e.collapsedCellBoundaryWidth(table, cell, cell.row)
		bottom := e.collapsedCellBoundaryWidth(table, cell, cell.row+cell.rowSpan)
		cell.collapsedVerticalBorders = &[2]float64{top / 2, bottom / 2}
	}
}

func (e *engine) collapsedCellBoundaryWidth(table, cell *box, boundary int) float64 {
	groupTop, hasGroupTop := e.tableRowGroupTopBorder(table, boundary)
	width := 0.0

	for col := cell.col; col < cell.col+cell.span; col++ {
		side, _ := horizontalTableBorder(table, boundary, col)
		if hasGroupTop {
			side = resolveBorderConflict(groupTop, side)
		}

		if borderVisible(side) {
			width = max(width, borderPaint(side))
		}
	}

	return width
}

// cellVerticalBorderStyle is a local geometry copy, never a cascade mutation.
// Grid strokes still use cell.style and its full converted paint widths.
func cellVerticalBorderStyle(cell *box) ResolvedStyle {
	style := *cell.style
	if cell.collapsedVerticalBorders != nil {
		style.BorderTop.Width = cell.collapsedVerticalBorders[0]
		style.BorderBottom.Width = cell.collapsedVerticalBorders[1]
		// border-image uses PaintWidth for geometry; its inset must agree too.
		style.BorderTop.PaintWidth = style.BorderTop.Width
		style.BorderBottom.PaintWidth = style.BorderBottom.Width
	}

	return style
}
