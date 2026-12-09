//nolint:all // inline SVG serialize+raster path
package layout

import (
	"fmt"
	"strings"

	"github.com/rrebellion/gowkhtmltopdf/internal/html"
	"github.com/rrebellion/gowkhtmltopdf/internal/svg"
)

const cssTagSVG = "svg"

// buildInlineSVG rasterizes an inline <svg> subtree (with cascade presentation
// props baked into attributes). When paint is false, only size/imgRef are
// filled so the inline line placer can emit at the final position (same
// contract as buildImage); painting at (0,0) here left stray SVGs on the
// masthead and hid logo.png.
func (e *engine) buildInlineSVG(node *html.Node, sty ResolvedStyle, posX, posY float64, paint bool) *box {
	return e.buildSizedInlineSVG(node, sty, posX, posY, paint, e.usedInlineSVGSize(node, sty))
}

func (e *engine) buildSizedInlineSVG(
	node *html.Node, sty ResolvedStyle, posX, posY float64, paint bool, size imageUsedSize,
) *box {
	boxNode := &box{ //nolint:exhaustruct // intentional zero fields
		node: node, style: e.stylePtr(node), kind: boxKindReplaced, x: posX, y: posY,
	}

	data := e.serializeInlineSVGViewport(node, size)
	ref := &imageRef{src: "#inline-svg"} //nolint:exhaustruct // synthetic raster
	if size.w > 0 && size.h > 0 {
		if png, pw, ph, err := svg.Rasterize(data, 1024); err == nil && len(png) > 0 {
			ref.data, ref.w, ref.h = png, pw, ph
		}
	}
	boxNode.img = ref

	padL := e.scalePt(sty.PaddingLeft)
	padR := e.scalePt(sty.PaddingRight)
	padT := e.scalePt(sty.PaddingTop)
	padB := e.scalePt(sty.PaddingBottom)
	borderL := e.scalePt(borderPaint(sty.BorderLeft))
	borderR := e.scalePt(borderPaint(sty.BorderRight))
	borderT := e.scalePt(borderPaint(sty.BorderTop))
	borderB := e.scalePt(borderPaint(sty.BorderBottom))
	boxNode.w = size.w + padL + padR + borderL + borderR
	boxNode.height = size.h + padT + padB + borderT + borderB

	if paint && ref.data != nil && !e.noEmit {
		imgX := posX + borderL + padL
		imgY := posY + borderT + padT
		opStart := len(e.ops)
		e.add((Op{ //nolint:exhaustruct // intentional zero fields
			Kind: OpImage, X: imgX, Y: imgY, W: size.w, H: size.h,
		}).withImage(ref.data, ref.w, ref.h, ""))
		e.prependChrome(opStart, boxNode, sty, posX, posY, boxNode.w, boxNode.height)
	}

	return boxNode
}

// serializeInlineSVG emits SVG XML for canvas rasterization, baking resolved
// fill/stroke presentation props onto each element as attributes.
func (e *engine) serializeInlineSVG(node *html.Node) []byte {
	var b strings.Builder
	e.writeSVGNode(&b, node)

	return []byte(b.String())
}

func (e *engine) writeSVGNode(b *strings.Builder, node *html.Node) {
	e.writeSVGNodeViewport(b, node, nil)
}

func (e *engine) writeSVGNodeViewport(b *strings.Builder, node *html.Node, viewport *imageUsedSize) {
	if node == nil {
		return
	}
	switch node.Type {
	case html.TextNode:
		b.WriteString(escapeXML(node.Text))
	case html.ElementNode:
		b.WriteByte('<')
		b.WriteString(node.Name)
		written := map[string]bool{}
		for k, v := range node.Attrs {
			if k == "style" || viewport != nil && (k == "width" || k == "height") {
				continue
			}
			if e.svgComputedPresentation(node, k) {
				continue
			}
			k = svgAttributeName(k)
			b.WriteByte(' ')
			b.WriteString(k)
			b.WriteString(`="`)
			b.WriteString(escapeXML(v))
			b.WriteByte('"')
			written[k] = true
		}
		if node.Name == cssTagSVG && !written["xmlns"] {
			b.WriteString(` xmlns="http://www.w3.org/2000/svg"`)
		}
		if viewport != nil {
			scale := e.scalePt(pxToPt(1))
			if scale <= 0 {
				scale = pxToPt(1)
			}
			fmt.Fprintf(b, ` width="%g" height="%g"`, viewport.w/scale, viewport.h/scale)
		}
		if e.hasStyle(node) {
			fmt.Fprintf(b, ` color="%s"`, cssColorHex(e.stylePtr(node).Color))
		}
		e.writeSVGPresentationAttrs(b, node, written)
		if len(node.Children) == 0 {
			b.WriteString("/>")
			return
		}
		b.WriteByte('>')
		for _, c := range node.Children {
			e.writeSVGNode(b, c)
		}
		b.WriteString("</")
		b.WriteString(node.Name)
		b.WriteByte('>')
	}
}

// HTML parsing lowercases attribute names, while SVG XML has case-sensitive
// names. Restore the SVG names understood by rasterizers when serializing.
func svgAttributeName(name string) string {
	switch strings.ToLower(name) {
	case "viewbox":
		return "viewBox"
	case "preserveaspectratio":
		return "preserveAspectRatio"
	case "gradientunits":
		return "gradientUnits"
	case "gradienttransform":
		return "gradientTransform"
	case "patternunits":
		return "patternUnits"
	case "patterncontentunits":
		return "patternContentUnits"
	case "patterntransform":
		return "patternTransform"
	case "clippathunits":
		return "clipPathUnits"
	case "maskunits":
		return "maskUnits"
	case "maskcontentunits":
		return "maskContentUnits"
	case "markerwidth":
		return "markerWidth"
	case "markerheight":
		return "markerHeight"
	case "refx":
		return "refX"
	case "refy":
		return "refY"
	case "textlength":
		return "textLength"
	case "attributename":
		return "attributeName"
	case "basefrequency":
		return "baseFrequency"
	case "numoctaves":
		return "numOctaves"
	case "stddeviation":
		return "stdDeviation"
	case "specularconstant":
		return "specularConstant"
	case "specularexponent":
		return "specularExponent"
	case "kernelmatrix":
		return "kernelMatrix"
	case "kernelunitlength":
		return "kernelUnitLength"
	case "limitingconeangle":
		return "limitingConeAngle"
	default:
		return name
	}
}

func (e *engine) writeSVGPresentationAttrs(b *strings.Builder, node *html.Node, written map[string]bool) {
	if !e.hasStyle(node) {
		return
	}

	st := e.stylePtr(node)
	if st.FillSet && !written["fill"] {
		if st.FillNone {
			b.WriteString(` fill="none"`)
		} else if st.FillCurrentColor {
			fmt.Fprintf(b, ` fill="%s"`, cssColorHex(st.Color))
		} else {
			fmt.Fprintf(b, ` fill="%s"`, cssColorHex(st.Fill))
		}
	}
	if !st.FillNone && st.FillOpacity >= 0 && !written["fill-opacity"] {
		fmt.Fprintf(b, ` fill-opacity="%g"`, st.FillOpacity)
	}
	if st.StrokeSet && !written["stroke"] {
		if st.StrokeNone {
			b.WriteString(` stroke="none"`)
		} else if st.StrokeCurrentColor {
			fmt.Fprintf(b, ` stroke="%s"`, cssColorHex(st.Color))
		} else {
			fmt.Fprintf(b, ` stroke="%s"`, cssColorHex(st.Stroke))
		}
	}
	if st.StrokeWidthSet && st.StrokeWidth > 0 && !written["stroke-width"] {
		fmt.Fprintf(b, ` stroke-width="%g"`, st.StrokeWidth)
	}
	// Canvas applies stroke-opacity to the transparent default stroke by
	// replacing its alpha. Emitting it without a stroke invents a black
	// outline; emitting it after stroke=none resurrects that outline.
	hasStroke := st.StrokeSet && !st.StrokeNone || written["stroke"]
	if hasStroke && !st.StrokeNone && st.StrokeOpacity >= 0 && !written["stroke-opacity"] {
		fmt.Fprintf(b, ` stroke-opacity="%g"`, st.StrokeOpacity)
	}
}

func cssColorHex(c [3]float64) string {
	r := int(c[0]*255 + 0.5)
	g := int(c[1]*255 + 0.5)
	bl := int(c[2]*255 + 0.5)
	if r < 0 {
		r = 0
	}
	if g < 0 {
		g = 0
	}
	if bl < 0 {
		bl = 0
	}
	if r > 255 {
		r = 255
	}
	if g > 255 {
		g = 255
	}
	if bl > 255 {
		bl = 255
	}

	var buf [7]byte

	out := append(buf[:0], '#')
	out = appendHexByte(out, byte(r))
	out = appendHexByte(out, byte(g))
	out = appendHexByte(out, byte(bl))

	return string(out)
}

// appendHexByte appends b as a zero-padded 2-digit lowercase hex number.
func appendHexByte(dst []byte, b byte) []byte {
	const hexDigits = "0123456789abcdef"

	return append(dst, hexDigits[b>>4], hexDigits[b&0x0F])
}

// xmlEscaper escapes the five predefined XML entities. It is package level
// because escapeXML runs once per serialized SVG node.
//
//nolint:gochecknoglobals // immutable escaper, safe to share
var xmlEscaper = strings.NewReplacer(
	`&`, "&amp;",
	`<`, "&lt;",
	`>`, "&gt;",
	`"`, "&quot;",
	`'`, "&apos;",
)

func escapeXML(s string) string {
	return xmlEscaper.Replace(s)
}

// collectInlineSVGItem flattens an inline <svg> into one replaced inline item.
// paint=false so emitInlineImage places the bitmap at the line position.
func (e *engine) collectInlineSVGItem(node *html.Node, sty ResolvedStyle, out *[]inlineItem) {
	svgBox := e.buildInlineSVG(node, sty, 0, 0, false)
	item := inlineItem{ //nolint:exhaustruct // intentional zero fields
		img: true, w: svgBox.w, h: svgBox.height, style: e.stylePtr(node),
		imgRef:  svgBox.img,
		marginL: e.scalePt(sty.MarginLeft), marginR: e.scalePt(sty.MarginRight),
	}
	if factor := e.inlineSVGBodyZoom(node); factor > 0 && factor != 1 {
		item.paintW = (svgBox.w - e.inlineChromeLeft(&sty) - e.inlineChromeRight(&sty)) / factor
		item.paintH = (svgBox.height - e.inlineChromeTop(&sty) - e.inlineChromeBottom(&sty)) / factor
	}
	*out = append(*out, item)
}

// inlineSVGBodyZoom returns the body zoom only for SVG without a viewBox.
// WebKit zooms the replaced-element box but keeps such SVG's user-space
// drawing at its authored size. SVGs with a viewBox scale their drawing with
// the viewport and must keep the usual paint dimensions.
func (e *engine) inlineSVGBodyZoom(node *html.Node) float64 {
	if inlineSVGViewBoxRatio(node) > 0 {
		return 1
	}
	for parent := node; parent != nil; parent = parent.Parent {
		if parent.Name == "body" {
			style := e.stylePtr(parent)
			if style != nil && style.Zoom > 0 && style.Zoom != 1 {
				return style.Zoom
			}
			return 1
		}
	}
	return 1
}
