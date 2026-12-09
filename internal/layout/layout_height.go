package layout

// applyHeightConstraints enforces the used/min/max-height constraints on the
// current content height (extracted so buildBlock stays readable).
// cbH is the containing-block height for % heights: <0 means indefinite (auto).
func (e *engine) applyHeightConstraints(style ResolvedStyle, curY float64) float64 {
	return e.applyHeightConstraintsWithCB(&style, curY, -1)
}

func (e *engine) clampBlockMaxHeight(style *ResolvedStyle, curY, cbH, vChrome float64) float64 {
	if style.MaxHeightPercent >= 0 && cbH >= 0 && cbH < 1e12 {
		maxH := cbH * style.MaxHeightPercent / oneHundred
		if style.BoxSizing != borderBox {
			maxH += vChrome
		}

		if curY > maxH {
			return maxH
		}

		return curY
	}

	if style.MaxHeight >= 0 {
		maxHeight := e.scalePt(style.MaxHeight)
		if style.BoxSizing != borderBox {
			maxHeight += vChrome
		}

		if curY > maxHeight {
			return maxHeight
		}
	}

	return curY
}

func (e *engine) calcMinHeight(style *ResolvedStyle, cbH, vChrome float64) float64 {
	if style.MinHeightPercent >= 0 && cbH >= 0 && cbH < 1e12 {
		minH := cbH * style.MinHeightPercent / oneHundred
		if style.BoxSizing != borderBox {
			minH += vChrome
		}

		if minH < 0 {
			return 0
		}

		return minH
	}

	minHeight := e.scalePt(style.MinHeight)
	if style.BoxSizing != borderBox {
		minHeight += vChrome
	}

	if minHeight < 0 {
		return 0
	}

	return minHeight
}

func (e *engine) clampBlockMinHeight(style *ResolvedStyle, curY, cbH, vChrome float64) float64 {
	minH := e.calcMinHeight(style, cbH, vChrome)
	if minH > 0 && curY < minH {
		return minH
	}

	return curY
}

// borderBoxBottom adds a box's auto bottom chrome (padding-bottom and
// border-bottom) to a content-flow bottom. Every formatting context calls it
// so an auto-height bordered box is the same height whether it is a block,
// flex container, multicol container, grid, table, or measured cell. The
// border-image device width is used when the border paints as an image.
func (e *engine) borderBoxBottom(style ResolvedStyle, contentBottom float64) float64 {
	boxStyle := &style
	contentBottom += e.scalePt(boxStyle.PaddingBottom)
	contentBottom += e.scalePt(borderLayoutWidth(boxStyle, boxStyle.BorderBottom))

	return contentBottom
}

// applyHeightConstraintsWithCB is the definite-CB form for min/max percent.
func (e *engine) applyHeightConstraintsWithCB(style *ResolvedStyle, curY float64, cbH float64) float64 {
	if h, ok := resolveUsedHeight(style, cbH, e); ok {
		if style.HeightPercent >= 0 {
			curY = h
		} else if curY < h {
			curY = h
		}
	}

	vChrome := 0.0
	if style.BoxSizing != borderBox {
		vChrome = style.verticalChrome(e)
	}

	curY = e.clampBlockMaxHeight(style, curY, cbH, vChrome)

	return e.clampBlockMinHeight(style, curY, cbH, vChrome)
}

// clampBlockMinMax applies the min/max-width constraints to w.
func clampBlockMinMax(eng *engine, style *ResolvedStyle, availW, width float64) float64 {
	width = clampBlockMaxWidth(eng, style, availW, width)

	return clampBlockMinWidth(eng, style, availW, width)
}

func clampBlockMinWidth(eng *engine, style *ResolvedStyle, availW, width float64) float64 {
	hChrome := 0.0
	if style.BoxSizing != borderBox {
		hChrome = style.horizontalChrome(eng)
	}

	if style.MinWidthPercent >= 0 && availW > 0 && availW < 1e12 {
		minW := availW * style.MinWidthPercent / oneHundred

		if style.BoxSizing != borderBox {
			minW += hChrome
		}

		if width < minW {
			return minW
		}

		return width
	}

	if style.MinWidth > 0 {
		minW := eng.scalePt(style.MinWidth)
		if style.BoxSizing != borderBox {
			minW += hChrome
		}

		if width < minW {
			return minW
		}
	}

	return width
}

func clampBlockMaxWidth(eng *engine, style *ResolvedStyle, availW, width float64) float64 {
	hChrome := 0.0
	if style.BoxSizing != borderBox {
		hChrome = style.horizontalChrome(eng)
	}

	if style.MaxWidthPercent >= 0 && availW > 0 && availW < 1e12 {
		maxW := availW * style.MaxWidthPercent / oneHundred

		if style.BoxSizing != borderBox {
			maxW += hChrome
		}

		if width > maxW {
			return maxW
		}

		return width
	}

	if style.MaxWidth >= 0 {
		maxW := eng.scalePt(style.MaxWidth)
		if style.BoxSizing != borderBox {
			maxW += hChrome
		}

		if width > maxW {
			return maxW
		}
	}

	return width
}

// resolveUsedHeight returns a definite border-box height when the style has a
// usable height. HeightPercent requires a definite containing-block height
// (cbH >= 0); otherwise the percentage is treated as auto (cyclic honesty).
func resolveUsedHeight(sty *ResolvedStyle, cbH float64, engN *engine) (float64, bool) {
	if sty.HeightPercent >= 0 {
		if cbH < 0 {
			return 0, false
		}

		height := cbH * sty.HeightPercent / oneHundred
		if sty.BoxSizing != borderBox {
			height += sty.verticalChrome(engN)
		}

		return height, true
	}

	if sty.Height < 0 {
		return 0, false
	}

	height := engN.scalePt(sty.Height)
	if sty.BoxSizing != borderBox {
		height += sty.verticalChrome(engN)
	}

	return height, true
}
