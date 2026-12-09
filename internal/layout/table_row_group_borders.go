package layout

import "github.com/rrebellion/gowkhtmltopdf/internal/html"

// tableRowGroupTopBorder supplies a group's top border only at its first
// placed row. The grid emitter keeps it in that row's pagination op range.
func (e *engine) tableRowGroupTopBorder(tableBox *box, rowIdx int) (border, bool) {
	var group *html.Node

	var empty border

	for _, cell := range tableBox.children {
		if cell.kind == boxKindCell && cell.row == rowIdx {
			group = e.tableCellRowGroup(cell.node, tableBox.node)

			break
		}
	}

	if group == nil {
		return empty, false
	}

	top := e.stylePtr(group).BorderTop
	if !borderVisible(top) {
		return empty, false
	}

	for _, cell := range tableBox.children {
		if cell.kind == boxKindCell && cell.row < rowIdx &&
			e.tableCellRowGroup(cell.node, tableBox.node) == group {
			return empty, false
		}
	}

	return top, true
}

func (e *engine) tableCellRowGroup(node, table *html.Node) *html.Node {
	if node == nil {
		return nil
	}

	for parent := node.Parent; parent != nil && parent != table; parent = parent.Parent {
		display := e.stylePtr(parent).Display
		switch display {
		case displayRowGroup, displayHeaderGroup, displayFooterGroup:
			return parent
		}

		switch parent.Name {
		case "thead", "tbody", "tfoot":
			return parent
		}
	}

	return nil
}
