//nolint:all // inline SVG paint probes
package layout

import (
	"bytes"
	"image/png"
	"strings"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
	"github.com/rrebellion/gowkhtmltopdf/internal/html"
)

func TestInlineSVGFillPaints(t *testing.T) {
	t.Parallel()

	res := layoutHTML(t, `<html><body>
<svg width="64" height="28" viewBox="0 0 64 28" xmlns="http://www.w3.org/2000/svg">
  <rect x="2" y="2" width="60" height="24" style="fill:#0a7;stroke:#333;"/>
</svg>
</body></html>`, sheet(t, `body { margin: 0; }`))

	var images int
	for _, op := range res.Ops {
		if op.Kind == OpImage && len(op.Image) > 0 {
			images++
		}
	}
	if images == 0 {
		t.Fatal("inline <svg> with fill produced no OpImage")
	}
}

func TestInlineSVGAttributeWidthIsNotClampedToTableCell(t *testing.T) {
	t.Parallel()

	root := mustParse(t, `<html><body><table><tr><td style="width:1px"><svg width="140" height="30" viewBox="180 0 225 140" xmlns="http://www.w3.org/2000/svg"><rect x="180" y="0" width="225" height="140" fill="#2f67bb"/></svg></td></tr></table></body></html>`)
	styles := resolveStyles(root, []*css.Stylesheet{sheet(t, `body{margin:0}`)}, "", testViewport, 800)
	eng := &engine{styles: styles, scale: 1, imgMaxW: pxToPt(1)}
	var svgNode *html.Node
	root.Walk(func(node *html.Node) {
		if svgNode == nil && node.Type == html.ElementNode && node.Name == "svg" {
			svgNode = node
		}
	})
	if svgNode == nil {
		t.Fatal("SVG node missing")
	}

	boxNode := eng.buildInlineSVG(svgNode, eng.styleVal(svgNode), 0, 0, true)

	if !near(boxNode.w, pxToPt(140)) {
		t.Fatalf("SVG box width %.3fpt, want explicit width 140px", boxNode.w)
	}
	images := opsOfKind(&Result{Ops: eng.ops}, OpImage)
	if len(images) != 1 || !near(images[0].W, pxToPt(140)) {
		t.Fatalf("SVG paint ops = %#v, want one image of width 140px", images)
	}
	if !near(images[0].H, pxToPt(30)) {
		t.Fatalf("SVG paint height %.3fpt, want declared viewport height 30px", images[0].H)
	}
}

func TestInlineSVGObjectFitContainsViewportBitmap(t *testing.T) {
	t.Parallel()

	sty := ResolvedStyle{ObjectFit: "fill", ObjectPositionX: "50%", ObjectPositionY: "50%"}
	x, y, w, h := applyObjectFitToPaint(sty, 0, 0, pxToPt(140), pxToPt(30), pxToPt(140), pxToPt(30))
	if !near(w, pxToPt(140)) || !near(h, pxToPt(30)) {
		t.Fatalf("contained SVG viewport = %.3fx%.3fpt, want 140x30 CSS px", w, h)
	}
	if !near(x, 0) || !near(y, 0) {
		t.Fatalf("contained SVG origin = %.3f,%.3fpt, want 0,0", x, y)
	}
}

func TestInlineSVGSigningLogoSerializedRasterBounds(t *testing.T) {
	t.Parallel()

	root := mustParse(t, `<html><body><svg width="140" height="30" viewBox="180 0 225 140" fill="none" xmlns="http://www.w3.org/2000/svg"><path d="M387.518 31.0701L400.81 17.959H392.411L380.33 30.2278V17.959H373.541V45.7387H380.33V32.4845L392.459 45.7387H400.937L387.518 31.0701Z" fill="#2f67bb"/><path d="M0 0V7.00849L41.9473 10.9498L78.9221 14.0964L0 21.6929V34.1843L41.9473 38.205L78.9221 41.4152L0 55.8772V35.3285L41.9473 31.3237L4.78123 28.0975L41.9473 24.5059L83.8946 20.501V7.97792L0 0Z" fill="#2f67bb"/></svg></body></html>`)
	styles := resolveStyles(root, []*css.Stylesheet{sheet(t, `body{margin:0}`)}, "print", 500, 800)
	eng := &engine{styles: styles, scale: 1}
	var node *html.Node
	root.Walk(func(n *html.Node) {
		if node == nil && n.Type == html.ElementNode && n.Name == "svg" {
			node = n
		}
	})
	boxNode := eng.buildInlineSVG(node, eng.styleVal(node), 0, 0, true)
	if boxNode.img == nil || len(boxNode.img.data) == 0 {
		t.Fatal("inline SVG produced no raster")
	}
	img, err := png.Decode(bytes.NewReader(boxNode.img.data))
	if err != nil {
		t.Fatal(err)
	}
	if boxNode.img.w != 560 || boxNode.img.h != 120 {
		t.Fatalf("encoded raster size=%dx%d, want supersampled 560x120", boxNode.img.w, boxNode.img.h)
	}
	bounds := img.Bounds()
	minX, maxX := bounds.Max.X, bounds.Min.X
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, alpha := img.At(x, y).RGBA()
			if alpha != 0 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
			}
		}
	}
	if minX < 20 || minX > 40 || maxX < bounds.Max.X/2 {
		t.Fatalf("serialized SVG alpha bbox=%d..%d width=%d in raster %v, want the visible left fragment at the original viewBox offset", minX, maxX, maxX-minX, bounds)
	}
}

func TestInlineSVGStampViewBoxVisibleBounds(t *testing.T) {
	t.Parallel()

	root := mustParse(t, `<html><body><svg width="150" height="40" viewBox="290 0 50 170" fill="none" xmlns="http://www.w3.org/2000/svg">
<path d="M387.518 31.0701L400.81 17.959H392.411L380.33 30.2278V17.959H373.541V45.7387H380.33V32.4845L392.459 45.7387H400.937L387.518 31.0701Z" fill="#2f67bb"/>
<path d="M124.392 10.1553H106.988V45.7381H114.224V34.2162H123.978C131.962 34.2479 137.301 29.4008 137.253 22.0904C137.253 14.923 132.122 10.1553 124.392 10.1553ZM122.846 28.4632H114.24V15.9083H122.846C127.293 15.9083 129.89 18.1968 129.89 22.0904C129.89 26.1111 127.293 28.4632 122.846 28.4632Z" fill="#2f67bb"/>
<path d="M154.53 17.4512C145.557 17.4512 139.915 23.0135 139.915 31.8814C139.915 40.7174 145.557 46.248 154.53 46.248C163.534 46.248 169.176 40.7174 169.176 31.8814C169.176 23.0135 163.534 17.4512 154.53 17.4512ZM154.53 40.8605C149.557 40.8605 146.688 37.1576 146.688 31.9608C146.688 26.4303 149.605 22.8863 154.53 22.8863C159.646 22.8863 162.466 26.3191 162.466 31.643C162.466 37.4278 159.789 40.8605 154.53 40.8605Z" fill="#2f67bb"/>
<path d="M295.049 27.3666C298.555 26.0158 300.882 23.1075 300.882 19.2774C300.882 13.8105 296.754 10.1553 289.614 10.1553H271.271V45.7381H277.885H278.347H290.124C297.822 45.7381 302.205 41.9875 302.205 35.9961C302.221 31.5939 299.448 28.6062 295.049 27.3666ZM278.363 15.6699H288.403C291.878 15.6699 293.854 17.4021 293.854 20.3422C293.854 23.2823 291.846 25.0145 288.355 25.0145H278.363V15.6699ZM289.041 40.2552H278.347V30.5609H289.041C292.69 30.5609 294.826 32.3727 294.826 35.424C294.842 38.4594 292.69 40.2552 289.041 40.2552Z" fill="#2f67bb"/>
<path d="M320.581 17.4512C311.609 17.4512 305.967 23.0135 305.967 31.8814C305.967 40.7174 311.609 46.248 320.581 46.248C329.586 46.248 335.228 40.7174 335.228 31.8814C335.228 23.0135 329.586 17.4512 320.581 17.4512ZM320.581 40.8605C315.609 40.8605 312.74 37.1576 312.74 31.9608C312.74 26.4303 315.657 22.8863 320.581 22.8863C325.697 22.8863 328.518 26.3191 328.518 31.643C328.518 37.4278 325.841 40.8605 320.581 40.8605Z" fill="#2f67bb"/>
<path d="M200.827 17.959H192.428L180.348 30.2278V17.959H173.574V45.7387H180.348V32.4845L192.476 45.7387H200.955L187.551 31.0701L200.827 17.959Z" fill="#2f67bb"/>
<path d="M215.712 17.4648C206.979 17.4648 201.146 23.1225 201.146 31.609C201.146 40.6358 206.979 46.3093 216.302 46.3093C222.725 46.3093 227.713 43.6871 229.817 37.0282L223.012 36.9964C221.848 39.6663 219.713 40.9854 216.19 40.9854C211.553 40.9854 208.206 38.1407 208.015 33.6908H230.072C230.662 23.5993 225.562 17.4648 215.712 17.4648ZM208.126 28.9232C208.317 25.5381 211.6 22.6139 215.728 22.6139C220.701 22.6139 223.203 25.7606 223.442 28.9232C223.41 28.9073 208.126 28.9232 208.126 28.9232Z" fill="#2f67bb"/>
<path d="M231.698 23.4418H241.42V45.7387H248.13V23.4418H257.915V17.959H231.698V23.4418Z" fill="#2f67bb"/>
<path d="M355.818 17.4512C351.786 17.4512 348.551 18.802 346.113 21.3925L346.065 17.9597H339.674V55.9263H346.447C346.447 55.9263 346.447 42.5292 346.447 42.5768C348.647 44.9289 351.946 46.2639 355.802 46.2639C363.691 46.2639 368.951 40.781 368.951 32.0244C368.967 23.0611 363.707 17.4512 355.818 17.4512ZM354.129 40.7651C349.236 40.7651 346.336 37.4754 346.336 31.8814C346.336 26.2714 349.236 22.9817 354.129 22.9817C359.07 22.9817 362.002 26.3508 362.002 32.0721C361.986 37.539 359.07 40.7651 354.129 40.7651Z" fill="#2f67bb"/>
<path d="M0 0V7.00849L41.9473 10.9498L78.9221 14.0964C79.1452 14.1123 79.1452 14.4461 78.9221 14.462L41.9473 17.6722L0 21.6929V34.1843L41.9473 38.205L78.9221 41.4152C79.1452 41.4311 79.1452 41.7649 78.9221 41.7808L41.9473 44.9274L0 48.8687V55.8772L83.8946 47.8516V35.3285L41.9473 31.3237L4.78123 28.0975C4.5581 28.0816 4.5581 27.7479 4.78123 27.732L41.9473 24.5059L83.8946 20.501V7.97792L0 0Z" fill="#2f67bb"/>
</svg></body></html>`)
	styles := resolveStyles(root, []*css.Stylesheet{sheet(t, `body{margin:0}`)}, "print", 500, 800)
	eng := &engine{styles: styles, scale: 1}
	var node *html.Node
	root.Walk(func(n *html.Node) {
		if node == nil && n.Type == html.ElementNode && n.Name == "svg" {
			node = n
		}
	})
	boxNode := eng.buildInlineSVG(node, eng.styleVal(node), 0, 0, true)
	if boxNode.img == nil || len(boxNode.img.data) == 0 {
		t.Fatal("stamp SVG produced no raster")
	}
	img, err := png.Decode(bytes.NewReader(boxNode.img.data))
	if err != nil {
		t.Fatal(err)
	}
	bounds := img.Bounds()
	minX, minY, maxX, maxY := bounds.Max.X, bounds.Max.Y, bounds.Min.X, bounds.Min.Y
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, alpha := img.At(x, y).RGBA()
			if alpha == 0 {
				continue
			}
			if x < minX {
				minX = x
			}
			if x > maxX {
				maxX = x
			}
			if y < minY {
				minY = y
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	got := [4]int{minX, minY, maxX, maxY}
	want := [4]int{4, 0, 380, 52}
	if got != want {
		t.Fatalf("stamp SVG visible bounds=%v in raster %v, want preserved overflow scale and origin near %v", got, bounds, want)
	}
}

func TestInlineSVGStampPreservesAuthoredViewBoxScale(t *testing.T) {
	t.Parallel()

	root := mustParse(t, `<html><body><svg width="150" height="40" viewBox="290 0 50 170" fill="none" xmlns="http://www.w3.org/2000/svg">
<path d="M387 31H400V45H387Z" fill="#2f67bb"/>
<path d="M0 0H84V56H0Z" fill="#2f67bb"/>
</svg></body></html>`)
	styles := resolveStyles(root, []*css.Stylesheet{sheet(t, `body{margin:0}`)}, "print", 500, 800)
	eng := &engine{styles: styles, scale: 1}
	var node *html.Node
	root.Walk(func(n *html.Node) {
		if node == nil && n.Type == html.ElementNode && n.Name == "svg" {
			node = n
		}
	})
	boxNode := eng.buildInlineSVG(node, eng.styleVal(node), 0, 0, true)
	img, err := png.Decode(bytes.NewReader(boxNode.img.data))
	if err != nil {
		t.Fatal(err)
	}
	var minX, minY, maxX, maxY int
	bounds := img.Bounds()
	minX, minY, maxX, maxY = bounds.Max.X, bounds.Max.Y, bounds.Min.X, bounds.Min.Y
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, alpha := img.At(x, y).RGBA()
			if alpha == 0 {
				continue
			}
			minX, minY = min(minX, x), min(minY, y)
			maxX, maxY = max(maxX, x), max(maxY, y)
		}
	}
	got := [4]int{minX, minY, maxX, maxY}
	if got[0] < 0 || got[0] > 10 || got[1] != 0 || got[2] < 300 || got[2] > 400 || got[3] < 40 || got[3] > 65 {
		t.Fatalf("stamp alpha bounds=%v, want preserved viewBox scale near [4,0,380,53]", got)
	}
}

func TestInlineSVGFillOpacityPaints(t *testing.T) {
	t.Parallel()

	res := layoutHTML(t, `<html><body>
<svg width="64" height="28" viewBox="0 0 64 28" xmlns="http://www.w3.org/2000/svg">
  <rect x="2" y="2" width="60" height="24" style="fill-opacity:0.5;fill:#cde;stroke:#333;"/>
</svg>
</body></html>`, sheet(t, `body{margin:0}`))

	var images int
	for _, op := range res.Ops {
		if op.Kind == OpImage && len(op.Image) > 0 {
			images++
		}
	}
	if images == 0 {
		t.Fatal("inline <svg> with fill-opacity produced no OpImage")
	}
}

func TestSerializeInlineSVGBakesFill(t *testing.T) {
	t.Parallel()

	root := mustParse(t, `<html><body>
<svg width="10" height="10"><rect style="fill:#0a7;fill-opacity:0.5"/></svg>
</body></html>`)
	sheets := []*css.Stylesheet{sheet(t, `body{margin:0}`)}
	styles := resolveStyles(root, sheets, "print", 500, 800)
	eng := &engine{styles: styles, scale: 1}
	var svgNode *html.Node
	root.Walk(func(node *html.Node) {
		if svgNode == nil && node.Type == html.ElementNode && node.Name == "svg" {
			svgNode = node
		}
	})
	if svgNode == nil {
		t.Fatal("svg missing")
	}
	out := string(eng.serializeInlineSVG(svgNode))
	if !strings.Contains(out, `fill-opacity="0.5"`) {
		t.Fatalf("missing fill-opacity in %s", out)
	}
	if !strings.Contains(out, `fill="`) {
		t.Fatalf("missing fill in %s", out)
	}
}

func TestSerializeInlineSVGRestoresCaseSensitiveAttributeNames(t *testing.T) {
	t.Parallel()

	root := mustParse(t, `<html><body><svg viewBox="0 0 10 10" preserveAspectRatio="none"/></body></html>`)
	styles := resolveStyles(root, nil, "print", 500, 800)
	eng := &engine{styles: styles, scale: 1}
	var node *html.Node
	root.Walk(func(n *html.Node) {
		if node == nil && n.Type == html.ElementNode && n.Name == "svg" {
			node = n
		}
	})

	serialized := string(eng.serializeInlineSVG(node))
	if !strings.Contains(serialized, `viewBox="0 0 10 10"`) ||
		!strings.Contains(serialized, `preserveAspectRatio="none"`) {
		t.Fatalf("case-sensitive SVG attributes were not restored: %s", serialized)
	}
}
