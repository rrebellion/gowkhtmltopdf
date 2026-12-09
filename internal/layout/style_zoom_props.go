package layout

import (
	"math"
	"strconv"
	"strings"

	"github.com/rrebellion/gowkhtmltopdf/internal/html"
)

const percentScale = 100

// bodyLayoutZoom composes document-wide body zoom with the caller's zoom.
// The engine scales fonts, images, and box lengths together, leaving the
// resolved styles and the physical page dimensions unchanged.
// Nested element zoom is not implemented here.
func bodyLayoutZoom(root *html.Node, styles map[*html.Node]*ResolvedStyle, zoom float64) float64 {
	var body *html.Node
	root.Walk(func(node *html.Node) {
		if body == nil && node.Name == "body" {
			body = node
		}
	})
	bodyStyle := styles[body]

	if bodyStyle == nil || bodyStyle.Zoom <= 0 || bodyStyle.Zoom == 1 {
		return zoom
	}

	return zoomScale(zoom) * bodyStyle.Zoom
}

func applyZoomProps(
	style *ResolvedStyle, prop, value string, _ float64,
	_ *styleContext, _ *ResolvedStyle, _ bool,
) bool {
	if prop != "zoom" {
		return false
	}

	value = strings.TrimSpace(strings.ToLower(value))
	if value == "normal" {
		style.Zoom = 1

		return true
	}

	var scale float64

	if strings.HasSuffix(value, "%") {
		parsed, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(value, "%")), 64)
		if err != nil {
			return false
		}

		scale = parsed / percentScale
	} else {
		parsed, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return false
		}

		scale = parsed
	}

	if scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return false
	}

	style.Zoom = scale

	return true
}
