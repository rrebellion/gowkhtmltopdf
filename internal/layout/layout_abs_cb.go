package layout

import "github.com/rrebellion/gowkhtmltopdf/internal/html"

// absCBFrame collects out-of-flow descendants for the nearest positioned
// containing block while its in-flow box is still being laid out.
type absCBFrame struct {
	parent   *absCBFrame
	box      *box
	x        float64
	y        float64
	w        float64
	children []deferredAbsChild
}

// deferredAbsChild retains the in-flow static position of an absolute child.
// Its containing block can be a more distant positioned ancestor, while its
// static position belongs to this anchor box.
type deferredAbsChild struct {
	node    *html.Node
	anchor  *box
	staticX float64
	staticY float64
}

type deferredAbsCBData struct {
	height  float64
	staticX float64
	staticY float64
}

// pushAbsCBFrame starts collecting out-of-flow descendants when this box
// establishes an absolute-position containing block.
func (e *engine) pushAbsCBFrame(
	boxNode *box, style ResolvedStyle, contentX, contentW, posY float64,
) *absCBFrame {
	// Old WebKit leaves RenderView's height content-driven while printing
	// (RenderView::computeLogicalHeight). Collect root-positioned children
	// until normal flow has established that height, not the paper height.
	printRoot := e.opts.Media == mediaPrint && boxNode.node != nil && boxNode.node.Name == htmlDocument
	if style.Position == "" || style.Position == "static" {
		if !printRoot && !style.HasTransform && !containsLayout(style) && !containsPaint(style) {
			return nil
		}
	}

	frame := &absCBFrame{
		children: nil,
		parent:   e.absCB,
		box:      boxNode,
		x:        contentX - e.scalePt(style.PaddingLeft),
		y:        posY + e.scalePt(borderLayoutWidth(&style, style.BorderTop)),
		w: contentW +
			e.scalePt(style.PaddingLeft) +
			e.scalePt(style.PaddingRight),
	}
	e.absCB = frame

	return frame
}

// finishAbsCBFrame lays out collected descendants after the containing block
// has its final dimensions, so top/bottom offsets resolve against that box.
//
//nolint:cyclop // Frame completion handles deferred children and their anchors in one pass.
func (e *engine) finishAbsCBFrame(frame *absCBFrame) {
	if frame == nil {
		return
	}

	e.absCB = frame.parent

	if frame.box == nil || len(frame.children) == 0 {
		return
	}

	height := frame.box.height -
		e.scalePt(borderLayoutWidth(frame.box.style, frame.box.style.BorderTop)) -
		e.scalePt(borderLayoutWidth(frame.box.style, frame.box.style.BorderBottom))
	if height < 0 {
		height = 0
	}

	if e.absCBData == nil {
		e.absCBData = make(map[*html.Node]deferredAbsCBData, len(frame.children))
	}

	for _, child := range frame.children {
		childHeight := height
		if frame.box.node != nil && frame.box.node.Name == "#document" &&
			e.stylePtr(child.node).Position == positionFixed {
			childHeight = e.opts.Height
		}
		e.absCBData[child.node] = deferredAbsCBData{
			height: childHeight, staticX: child.staticX, staticY: child.staticY,
		}
		ab := e.build(child.node, frame.w, frame.x, frame.y)
		delete(e.absCBData, child.node)

		if ab != nil {
			frame.box.children = append(frame.box.children, ab)
		}
	}
}

// deferOutOfFlowChildren routes deferred children to the active containing
// block, falling back to the caller's local block geometry when none exists.
//
//nolint:cyclop // Deferral records child order static positions and containing-block ownership.
func (e *engine) deferOutOfFlowChildren(
	parent *box, children []*html.Node, cbHeight, cbW, cbX, cbY float64,
) {
	// A measurement must not append children to an active ancestor frame.
	// The real layout pass will register them once with final table geometry.
	if len(children) == 0 || e.noEmit {
		return
	}

	if e.absCB != nil {
		for _, child := range children {
			e.absCB.children = append(e.absCB.children, deferredAbsChild{
				node: child, anchor: parent, staticX: cbX, staticY: cbY,
			})
		}

		return
	}

	if e.absCBData == nil {
		e.absCBData = make(map[*html.Node]deferredAbsCBData, len(children))
	}
	viewportW := e.opts.Width

	if viewportW <= 0 {
		viewportW = cbW
	}
	viewportH := e.opts.Height

	if viewportH <= 0 {
		viewportH = cbHeight
	}

	for _, child := range children {
		height := viewportH
		if style := e.stylePtr(child); style != nil && style.Position == positionFixed {
			height = cbHeight
		}
		e.absCBData[child] = deferredAbsCBData{
			height: height, staticX: cbX, staticY: cbY,
		}
	}

	e.flushDeferredFlowChildren(parent, children, viewportH, viewportW, 0, 0)

	for _, child := range children {
		delete(e.absCBData, child)
	}
}

func (e *engine) shiftDeferredAbsPosition(anchor *box, deltaX, deltaY float64) {
	if anchor == nil || deltaX == 0 && deltaY == 0 {
		return
	}

	for frame := e.absCB; frame != nil; frame = frame.parent {
		for i := range frame.children {
			if frame.children[i].anchor == anchor {
				frame.children[i].staticX += deltaX
				frame.children[i].staticY += deltaY
			}
		}
	}
}
