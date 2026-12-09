package layout

import (
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
	"github.com/rrebellion/gowkhtmltopdf/internal/html"
)

func TestBodyZoomRemGeometryValues(t *testing.T) {
	t.Parallel()

	ctx := &styleContext{remBase: 12, bodyZoom: 1.5}

	for _, testCase := range []struct {
		prop, value, want string
	}{
		{"width", "12rem", "96pt"},
		{"margin", "2.5rem .25rem 1.5rem", "20pt 2pt 12pt"},
		{"margin-left", "-.125rem", "-1pt"},
		{"line-height", "1.25rem", "10pt"},
		{"padding", "0 1REM", "0 8pt"},
		{"width", "calc(100% - 2rem)", "calc(100% - 16pt)"},
		{"height", "min(2rem, 3rem)", "min(16pt, 24pt)"},
		{"font-size", "2rem", "2rem"},
		{"content", `"12rem"`, `"12rem"`},
		{"background-image", "url(12rem.png)", "url(12rem.png)"},
		{"width", "180px", "180px"},
		{"width", "word12rem", "word12rem"},
		{"width", "12reminder", "12reminder"},
	} {
		t.Run(testCase.prop+"/"+testCase.value, func(t *testing.T) {
			t.Parallel()

			if got := bodyZoomRemGeometry(testCase.prop, testCase.value, ctx); got != testCase.want {
				t.Errorf("got %q, want %q", got, testCase.want)
			}
		})
	}

	if got := bodyZoomRemGeometry("width", "12rem", nil); got != "12rem" {
		t.Errorf("missing context changed value to %q", got)
	}
}

//nolint:cyclop // Validate several independent computed style properties in one resolution pass.
func TestBodyZoomRemStatementStyles(t *testing.T) {
	t.Parallel()

	root, err := html.Parse(`<html><body><table id="details"><tr id="row">
		<td id="label">Account</td><td>12345</td></tr></table></body></html>`)
	if err != nil {
		t.Fatal(err)
	}
	sheet, err := css.Parse(`body { zoom: 1.27; }
		table { margin: 2.5rem .25rem 1.5rem; }
		tr { line-height: 1.25rem; }
		td { width: 12rem; font-size: 11px; }`)

	if err != nil {
		t.Fatal(err)
	}
	styles, err := ResolveStyles(t.Context(), root, Options{
		Width: 400, Height: 800, Sheets: []*css.Stylesheet{sheet},
	})

	if err != nil {
		t.Fatal(err)
	}

	root.Walk(func(node *html.Node) {
		style := styles[node]

		switch node.Attribute("id") {
		case "details":
			if !near(style.MarginTop, 30/1.27) || !near(style.MarginBottom, 18/1.27) {
				t.Errorf("table margins = %.3f/%.3f, want %.3f/%.3f",
					style.MarginTop, style.MarginBottom, 30/1.27, 18/1.27)
			}
		case "row":
			if !near(style.LineHeight, 15/1.27) {
				t.Errorf("row line-height = %.3f, want %.3f", style.LineHeight, 15/1.27)
			}
		case "label":
			if !near(style.Width, 144/1.27) || !near(style.FontSize, 8.25) {
				t.Errorf("cell width/font size = %.3f/%.3f, want %.3f/8.25", style.Width, style.FontSize, 144/1.27)
			}
		}
	})
}

//nolint:cyclop // Compare box geometry and text scaling across two zoom variants.
func TestBodyZoomKeepsRemBoxGeometryWhileScalingText(t *testing.T) {
	t.Parallel()

	const source = `<html><body><div style="width:12rem;height:1.25rem;` +
		`margin-top:2.5rem;background:red"></div><p>Text</p></body></html>`
	render := func(zoom string) *Result {
		t.Helper()
		root, err := html.Parse(source)

		if err != nil {
			t.Fatal(err)
		}
		sheet, err := css.Parse(`body { margin: 0; zoom: ` + zoom + `; } p { margin: 0; font-size: 12pt; }`)

		if err != nil {
			t.Fatal(err)
		}
		result, err := Layout(root, Options{
			Width: 400, Height: 800, Zoom: 0.8, Background: true, Sheets: []*css.Stylesheet{sheet},
		})

		if err != nil {
			t.Fatal(err)
		}

		return result
	}
	plain, zoomed := render("1"), render("1.27")
	boxFill := func(result *Result) Op {
		t.Helper()

		for _, op := range result.Ops {
			if op.Kind == OpFillRect && op.R == 1 && op.G == 0 && op.B == 0 {
				return op
			}
		}

		t.Fatal("red box not found")

		return Op{}
	}
	first, second := boxFill(plain), boxFill(zoomed)

	if !near(first.W, second.W) || !near(first.H, second.H) {
		t.Errorf("rem box changed from %.3fx%.3f to %.3fx%.3f", first.W, first.H, second.W, second.H)
	}

	if !near(second.Y, first.Y) {
		t.Errorf("unexpected extra rem margin: box tops %.3f/%.3f", first.Y, second.Y)
	}

	if got, want := textOp(t, zoomed, "Text").Size, textOp(t, plain, "Text").Size*1.27; !near(got, want) {
		t.Errorf("font size = %.3f, want %.3f", got, want)
	}
}
