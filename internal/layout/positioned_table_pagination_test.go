package layout

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
	"github.com/rrebellion/gowkhtmltopdf/internal/pdf"
)

//nolint:cyclop,funlen // Keep all table header-group variants in one pagination contract.
func TestPrintRepeatsOnlyTableHeaderGroups(t *testing.T) {
	t.Parallel()

	logo := `<svg width="30" height="10" viewBox="0 0 30 10"><rect width="30" height="10" fill="#2f67bb"/></svg>`
	for _, testCase := range []struct {
		name, header, css string
		repeat            bool
	}{
		{"tbody-th", "<tbody><tr><th>" + logo + "</th></tr>", "", false},
		{"thead-th", "<thead><tr><th>" + logo + "</th></tr></thead><tbody>", "", true},
		{"thead-td", "<thead><tr><td>" + logo + "</td></tr></thead><tbody>", "", true},
		{"thead-row-group", "<thead><tr><th>" + logo + "</th></tr></thead><tbody>", "thead{display:table-row-group}", false},
		{"tbody-header-group",
			`<tbody class="header"><tr><th>` + logo + "</th></tr></tbody><tbody>",
			".header{display:table-header-group}", true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var body strings.Builder
			body.WriteString("<html><body><table>")
			body.WriteString(testCase.header)

			for i := range 40 {
				fmt.Fprintf(&body, "<tr><td>row %d</td></tr>", i)
			}

			body.WriteString("</tbody></table></body></html>")
			res, err := Layout(mustParse(t, body.String()), Options{
				Width: 300, Height: 180, Media: "print",
				Sheets: []*css.Stylesheet{sheet(t, `
body{margin:0;font-size:10pt;line-height:12pt}
table{width:200pt;border-spacing:0}
td,th{padding:2pt}`+testCase.css)},
			})

			if err != nil {
				t.Fatal(err)
			}

			if images := opsOfKind(res, OpImage); len(images) != 1 {
				t.Fatalf("before pagination: %d logos, want 1", len(images))
			}
			doc := pdf.NewDocument()

			if err := Paint(doc, res, PaintOptions{PageWidth: 300, PageHeight: 180}); err != nil {
				t.Fatal(err)
			}

			if doc.PageCount() < 2 {
				t.Fatal("test did not cross a page boundary")
			}
			images := opsOfKind(res, OpImage)

			if !testCase.repeat && len(images) != 1 {
				t.Fatalf("tbody header cell was cloned: %d logos, want 1", len(images))
			}

			if testCase.repeat && len(images) < 2 {
				t.Fatalf("table-header-group did not repeat: %d logos", len(images))
			}
		})
	}
}

//nolint:cyclop // Keep the frame geometry and pagination checks on the same captured layout.
func TestPositionedRoundedFrameContainsPaginatedTable(t *testing.T) {
	t.Parallel()

	var source strings.Builder
	source.WriteString(`<html><body><main></main><div class="stamp"><div class="frame"><table><tbody>`)

	for i := range 16 {
		fmt.Fprintf(&source, "<tr><td>row %d<br>second line</td></tr>", i)
	}

	source.WriteString("</tbody></table></div></div></body></html>")
	res, err := Layout(mustParse(t, source.String()), Options{
		Width: 300, Height: 200, Media: "print", Zoom: 0.8,
		Sheets: []*css.Stylesheet{sheet(t, `
html,body{margin:0;padding:0}
body{font-size:8pt;line-height:10pt}
main{height:120pt}
.stamp{position:absolute;top:120pt;left:10pt}
.frame{display:inline-block;border:2pt solid #2f67bb;border-radius:8pt;padding:6pt 0}
table{width:180pt;border-spacing:0}
td{padding:2pt}`)},
	})

	if err != nil {
		t.Fatal(err)
	}
	frame := findBoxByClass(t, res, "frame")
	doc := pdf.NewDocument()

	if err := Paint(doc, res, PaintOptions{PageWidth: 300, PageHeight: 200}); err != nil {
		t.Fatal(err)
	}

	if doc.PageCount() < 2 {
		t.Fatal("test did not cross a page boundary")
	}
	bottom := frame.y + frame.height
	inkBottom := frame.y
	borderBottom := frame.y

	for _, operation := range res.Ops {
		if operation.Kind == OpText {
			inkBottom = max(inkBottom, opInkBottom(operation))
		}

		if operation.Kind == OpStrokeRect && near(operation.X, frame.x) && near(operation.W, frame.w) {
			borderBottom = max(borderBottom, operation.Y+operation.H)
		}
	}

	if bottom < inkBottom-0.01 {
		t.Fatalf("frame bottom=%g before paginated text bottom=%g", bottom, inkBottom)
	}

	if borderBottom < inkBottom-0.01 {
		t.Fatalf("painted rounded border bottom=%g before text bottom=%g", borderBottom, inkBottom)
	}
}

func TestRoundedChromeExcludesIndependentPositionedDescendants(t *testing.T) {
	t.Parallel()

	for _, positionedScope := range []bool{false, true} {
		t.Run(fmt.Sprintf("positioned-scope=%v", positionedScope), func(t *testing.T) {
			t.Parallel()

			style := initialStyle()
			style.PaddingBottom = 10
			style.BorderLeft = border{Width: 2, Style: "solid"}
			style.BorderRight = border{Width: 2, Style: "solid"}
			positioned := initialStyle()
			positioned.Position = positionAbsolute
			child := &box{style: &positioned, y: 300, height: 10, opStart: 2, opEnd: 2}
			frame := &box{
				style: &style, w: 200, height: 100, opStart: 0, opEnd: 2,
				children: []*box{child},
			}
			res := &Result{root: frame, Ops: []Op{
				{Kind: OpStrokeRect, W: 200, H: 100, Radius: 8, Positioned: positionedScope},
				{Kind: OpImage, Y: 120, W: 10, H: 10, Positioned: positionedScope},
				{Kind: OpImage, Y: 300, W: 10, H: 10, Positioned: true},
			}}
			stretchPaginatedChrome(res)

			if !near(frame.height, 140) || !near(res.Ops[0].H, 140) {
				t.Fatalf("frame height=%g, painted height=%g, want 140 around own flow only", frame.height, res.Ops[0].H)
			}
		})
	}
}
