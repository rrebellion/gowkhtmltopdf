package layout

import (
	"math"
	"strconv"
	"strings"

	"github.com/rrebellion/gowkhtmltopdf/internal/html"
)

// usedInlineSVGSize resolves CSS sizes before rasterization. Raster pixel
// dimensions include supersampling and must never feed back into layout.
func (e *engine) usedInlineSVGSize(node *html.Node, style ResolvedStyle) imageUsedSize {
	return e.inlineSVGSize(node, style, e.imageContainingWidth(), e.containingBlockHeight())
}

// inlineSVGSize accepts negative bases for indefinite axes. Intrinsic table
// measurement passes an indefinite width instead of borrowing the page width.
func (e *engine) inlineSVGSize(node *html.Node, style ResolvedStyle, cbW, cbH float64) imageUsedSize {
	w := e.inlineSVGDimension(node.Attribute("width"), style.Width, style.WidthPercent, cbW, style)
	h := e.inlineSVGDimension(node.Attribute("height"), style.Height, style.HeightPercent, cbH, style)
	if style.BoxSizing == borderBox {
		if w >= 0 && (style.Width >= 0 || style.WidthPercent >= 0) {
			w = max(0, w-style.horizontalChrome(e))
		}
		if h >= 0 && (style.Height >= 0 || style.HeightPercent >= 0) {
			h = max(0, h-style.verticalChrome(e))
		}
	}
	definiteW := w >= 0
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
	case w >= 0 && h < 0 && ratio > 0:
		h = w / ratio
	case h >= 0 && w < 0 && ratio > 0:
		w = h * ratio
	case w < 0 && h < 0 && ratio > 0:
		// CSS's default replaced-element rectangle is 300x150 CSS px.
		w = e.scalePt(pxToPt(300))
		h = w / ratio
		if maxH := e.scalePt(pxToPt(150)); h > maxH {
			h = maxH
			w = h * ratio
		}
	}
	if w < 0 {
		w = e.scalePt(pxToPt(300))
	}
	if h < 0 {
		h = e.scalePt(pxToPt(150))
	}
	size := imageUsedSize{w: w, h: h}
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

func inlineSVGViewBoxRatio(node *html.Node) float64 {
	raw := node.Attribute("viewbox")
	if raw == "" {
		raw = node.Attribute("viewBox")
	}
	parts := strings.Fields(strings.ReplaceAll(raw, ",", " "))
	if len(parts) != 4 {
		return 0
	}
	w, errW := strconv.ParseFloat(parts[2], 64)
	h, errH := strconv.ParseFloat(parts[3], 64)
	if errW != nil || errH != nil || w <= 0 || h <= 0 ||
		math.IsNaN(w) || math.IsNaN(h) || math.IsInf(w, 0) || math.IsInf(h, 0) {
		return 0
	}
	return w / h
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
