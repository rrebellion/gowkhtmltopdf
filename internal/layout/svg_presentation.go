package layout

import "github.com/rrebellion/gowkhtmltopdf/internal/html"

// SVG presentation attributes are author declarations with zero specificity.
// Stylesheets and inline CSS can override them before serialization.
var svgPresentationProperties = [...]string{ //nolint:gochecknoglobals // immutable property names
	"color", "fill", "fill-opacity", "stroke", "stroke-opacity", "stroke-width",
}

func svgPresentationHints(node *html.Node) [len(svgPresentationProperties)]string {
	var hints [len(svgPresentationProperties)]string

	if isSVGElement(node) {
		for i, property := range svgPresentationProperties {
			hints[i] = node.Attribute(property)
		}
	}

	return hints
}

func isSVGElement(node *html.Node) bool {
	for current := node; current != nil; current = current.Parent {
		if current.Name == cssTagSVG {
			return true
		}
	}

	return false
}

// Keep unparsed paint servers intact. The rasterizer still handles gradients
// and patterns; layout only bakes the solid colors it can resolve.
func (e *engine) svgComputedPresentation(node *html.Node, name string) bool {
	if !e.hasStyle(node) {
		return false
	}
	style := e.stylePtr(node)

	switch name {
	case "color":
		return true
	case "fill":
		return style.FillSet
	case "stroke":
		return style.StrokeSet
	case "fill-opacity", "stroke-opacity":
		return true
	case "stroke-width":
		return style.StrokeWidthSet
	default:
		return false
	}
}
