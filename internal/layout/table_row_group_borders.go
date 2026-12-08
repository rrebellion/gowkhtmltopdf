package layout

import "github.com/rrebellion/gowkhtmltopdf/internal/html"

// tableRowGroupTopBorder supplies a group's top border only at its first
// placed row. The grid emitter keeps it in that row's pagination op range.
func (e *engine) tableRowGroupTopBorder(tableBox *box, rowIdx int) (border, bool) {
	var group *html.Node
	for _, cell := range tableBox.children {
		if cell.kind == boxKindCell && cell.row == rowIdx {
			group = e.tableCellRowGroup(cell.node, tableBox.node)
			break
		}
	}
	if group == nil {
		return border{}, false
	}

	top := e.stylePtr(group).BorderTop
	if !borderVisible(top) {
		return border{}, false
	}
	for _, cell := range tableBox.children {
		if cell.kind == boxKindCell && cell.row < rowIdx &&
			e.tableCellRowGroup(cell.node, tableBox.node) == group {
			return border{}, false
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
