package layout

import "strings"

// alignFixedAnonymousRowDecorations keeps a fixed text/media row's decoration
// origin with its baseline-aligned text. Anonymous rows have no tr box to
// carry that translation: aligning the text alone leaves its border and the
// peer's inline artwork behind. Keep the existing text and fixed-bottom
// geometry; apply the measured row translation only to those decorations.
//
// This compatibility path is limited to separate-border print tables with
// direct td/th children, one margin-bearing inline-block text cell and one
// in-flow media-only cell. Explicit rows, ordinary flow tables and independently
// positioned media retain their own positioning rules.
func (e *engine) alignFixedAnonymousRowDecorations(table *box, cells []*box, shifted *box, shift float64) {
	if shift <= 0 || e.opts.Media != "print" || table == nil || table.style == nil ||
		table.style.Position != positionFixed || len(cells) != 2 {
		return
	}

	var text, media *box
	for _, cell := range cells {
		if cell == nil || cell.node == nil || cell.node.Parent != table.node {
			return
		}
		hasText, hasMedia, positioned := e.fixedRowCellInk(cell)
		switch {
		case hasText && !hasMedia && !positioned && marginInlineBlockCell(cell):
			text = cell
		case !hasText && hasMedia && !positioned:
			media = cell
		default:
			return
		}
	}
	if text == nil || media == nil || text != shifted {
		return
	}

	for _, cell := range cells {
		for i := cell.opStart; i < cell.contentOpStart && i < len(e.ops); i++ {
			shiftOpY(&e.ops[i], shift)
		}
	}
	for i := media.contentOpStart; i <= media.contentOpEnd && i < len(e.ops); i++ {
		shiftOpY(&e.ops[i], shift)
	}
	for _, child := range media.children {
		shiftBoxGeometry(child, 0, shift)
		shiftDeferredChrome(e.deferredChrome, child, 0, shift)
	}
}

func (e *engine) fixedRowCellInk(cell *box) (text, media, positioned bool) {
	for i := cell.contentOpStart; i <= cell.contentOpEnd && i < len(e.ops); i++ {
		op := e.ops[i]
		if tableCellHasOutOfFlowOp(cell, i) {
			positioned = true
		}
		if op.Kind == OpText && strings.TrimSpace(op.Text) != "" {
			text = true
		}
		if op.Kind == OpImage && !op.IsBackground {
			media = true
		}
	}

	return text, media, positioned
}

func marginInlineBlockCell(cell *box) bool {
	for _, child := range cell.children {
		if child != nil && child.style != nil &&
			child.style.Display == cssDisplayInlineBlock &&
			(child.style.MarginTop > 0 || child.style.MarginBottom > 0) {
			return true
		}
	}

	return false
}
