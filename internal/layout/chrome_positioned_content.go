package layout

// Positioned is a paint-order flag inherited by an entire absolute/fixed
// subtree. It does not mean every operation is out of this box's own flow.
func chromePositionedContext(res *Result, boxNode *box, owners map[int]*box) bool {
	if boxNode.style != nil && outOfFlowStyle(boxNode.style) {
		return true
	}
	// Own chrome records the inherited paint scope too, so a static frame
	// nested inside an absolute stamp can recognize its own positioned ink.
	for idx := boxNode.opStart; idx <= boxNode.opEnd && idx < len(res.Ops); idx++ {
		if owner := owners[idx]; owner != nil && owner != boxNode {
			continue
		}

		if res.Ops[idx].Positioned && opOwnedBy(&res.Ops[idx], boxNode, opOwnerChrome) {
			return true
		}
	}

	return false
}

func outOfFlowStyle(style *ResolvedStyle) bool {
	return style != nil && (style.Position == positionAbsolute || style.Position == positionFixed)
}

// independentPositionedRanges excludes descendants with their own absolute
// or fixed positioning, not ordinary children inheriting Positioned.
func independentPositionedRanges(boxNode *box) [][2]int {
	var ranges [][2]int
	var walk func(*box)
	walk = func(parent *box) {
		for _, child := range parent.children {
			if child == nil {
				continue
			}

			if outOfFlowStyle(child.style) {
				if child.opStart >= 0 && child.opEnd >= child.opStart {
					ranges = append(ranges, [2]int{child.opStart, child.opEnd})
				}

				continue
			}

			walk(child)
		}
	}
	walk(boxNode)

	return ranges
}

func excludedPositionedInk(operation Op, index int, positionedContext bool, ranges [][2]int) bool {
	if !operation.Positioned {
		return false
	}

	if !positionedContext {
		return true
	}

	for _, span := range ranges {
		if index >= span[0] && index <= span[1] {
			return true
		}
	}

	return false
}
