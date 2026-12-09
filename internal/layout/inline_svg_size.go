package layout

import (
	"math"
	"strconv"
	"strings"

	"github.com/rrebellion/gowkhtmltopdf/internal/html"
)

const (
	defaultInlineSVGWidth  = 300
	defaultInlineSVGHeight = 150
	inlineSVGViewBoxParts  = 4
)

// usedInlineSVGSize resolves CSS sizes before rasterization. Raster pixel
// dimensions include supersampling and must never feed back into layout.
func (e *engine) usedInlineSVGSize(node *html.Node, style ResolvedStyle) imageUsedSize {
	return e.inlineSVGSize(node, style, e.imageContainingWidth(), e.containingBlockHeight())
}

// inlineSVGSize accepts negative bases for indefinite axes. Intrinsic table
// measurement passes an indefinite width instead of borrowing the page width.
//
//nolint:gocognit,cyclop,gocyclo,funlen // SVG sizing keeps intrinsic, CSS, and ratio rules together.
func (e *engine) inlineSVGSize(node *html.Node, style ResolvedStyle, cbW, cbH float64) imageUsedSize {
	width := e.inlineSVGDimension(node.Attribute("width"), style.Width, style.WidthPercent, cbW, style)
	height := e.inlineSVGDimension(node.Attribute("height"), style.Height, style.HeightPercent, cbH, style)

	if style.BoxSizing == borderBox {
		if width >= 0 && (style.Width >= 0 || style.WidthPercent >= 0) {
			width = max(0, width-style.horizontalChrome(e))
		}

		if height >= 0 && (style.Height >= 0 || style.HeightPercent >= 0) {
			height = max(0, height-style.verticalChrome(e))
		}
	}
	definiteW := width >= 0
	ratio := inlineSVGViewBoxRatio(node)

	if ratio == 0 {
		attrW := svgAbsoluteLength(node.Attribute("width"), style.FontSize)
		attrH := svgAbsoluteLength(node.Attribute("height"), style.FontSize)

		if attrW > 0 && attrH > 0 {
			ratio = attrW / attrH
		}
	}

	if style.AspectRatio > 0 {
		ratio = style.AspectRatio
	}

	switch {
	case width >= 0 && height < 0 && ratio > 0:
		height = width / ratio
	case height >= 0 && width < 0 && ratio > 0:
		width = height * ratio
	case width < 0 && height < 0 && ratio > 0:
		// CSS's default replaced-element rectangle is 300x150 CSS px.
		width = e.scalePt(pxToPt(defaultInlineSVGWidth))
		height = width / ratio

		if maxH := e.scalePt(pxToPt(defaultInlineSVGHeight)); height > maxH {
			height = maxH
			width = height * ratio
		}
	}

	if width < 0 {
		width = e.scalePt(pxToPt(defaultInlineSVGWidth))
	}

	if height < 0 {
		height = e.scalePt(pxToPt(defaultInlineSVGHeight))
	}
	size := imageUsedSize{w: width, h: height}
	// Intrinsic measurement has no percentage width basis, including for
	// max-width. Only a known containing block supplies a percentage limit.
	maxW := -1.0
	if style.MaxWidth >= 0 {
		maxW = e.scalePt(style.MaxWidth)
	}

	if style.MaxWidthPercent >= 0 && cbW >= 0 {
		limit := cbW * style.MaxWidthPercent / oneHundred
		if maxW < 0 || limit < maxW {
			maxW = limit
		}
	}

	if !definiteW && cbW >= 0 && (maxW < 0 || cbW < maxW) {
		maxW = cbW
	}

	return clampImageHeight(e, clampImageWidth(size, maxW), style)
}

func (e *engine) inlineSVGDimension(raw string, length, percent, basis float64, style ResolvedStyle) float64 {
	if percent >= 0 {
		if basis >= 0 {
			return basis * percent / oneHundred
		}

		return -1
	}

	if length >= 0 {
		return e.scalePt(length)
	}

	if value, ok := strings.CutSuffix(strings.TrimSpace(raw), "%"); ok {
		percent, err := strconv.ParseFloat(value, 64)
		if err == nil && basis >= 0 && percent >= 0 {
			return basis * percent / oneHundred
		}

		return -1
	}
	length = svgAbsoluteLength(raw, style.FontSize)

	if length < 0 {
		return -1
	}

	return e.scalePt(length)
}

func svgAbsoluteLength(raw string, fontSize float64) float64 {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.HasSuffix(raw, "%") {
		return -1
	}

	length, ok := plainLength(raw, fontSize, 0)

	if !ok || length < 0 || math.IsNaN(length) || math.IsInf(length, 0) {
		return -1
	}

	return length
}

//nolint:cyclop // Ratio validation must reject malformed and non-finite SVG dimensions.
func inlineSVGViewBoxRatio(node *html.Node) float64 {
	raw := node.Attribute("viewbox")
	if raw == "" {
		raw = node.Attribute("viewBox")
	}
	parts := strings.Fields(strings.ReplaceAll(raw, ",", " "))

	if len(parts) != inlineSVGViewBoxParts {
		return 0
	}

	viewBoxWidth, widthErr := strconv.ParseFloat(parts[2], 64)
	viewBoxHeight, heightErr := strconv.ParseFloat(parts[3], 64)

	if widthErr != nil || heightErr != nil || viewBoxWidth <= 0 || viewBoxHeight <= 0 ||
		math.IsNaN(viewBoxWidth) || math.IsNaN(viewBoxHeight) ||
		math.IsInf(viewBoxWidth, 0) || math.IsInf(viewBoxHeight, 0) {
		return 0
	}

	return viewBoxWidth / viewBoxHeight
}

func (e *engine) serializeInlineSVGViewport(node *html.Node, size imageUsedSize) []byte {
	var out strings.Builder
	e.writeSVGNodeViewport(&out, node, &size)

	return []byte(out.String())
}

func (e *engine) buildSVGInWidth(node *html.Node, style ResolvedStyle, width, x, y float64) *box {
	size := e.inlineSVGSize(node, style, width, e.containingBlockHeight())

	return e.buildSizedInlineSVG(node, style, x, y, true, size)
}
