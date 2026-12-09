package layout

import (
	"fmt"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
)

func TestInitialPrintMarginPreservesPadding(t *testing.T) {
	t.Parallel()

	for _, zoom := range []float64{0.8, 1, 1.27} {
		t.Run(fmt.Sprint(zoom), func(t *testing.T) {
			t.Parallel()

			styles := sheet(t, `body { padding-top:0.5rem }
				h1 { font:18px sans-serif; font-weight:bold }
				h2 { font:16px sans-serif; margin-top:2rem }`)
			res, err := Layout(mustParse(t, `<body><h1>Title</h1><h2>Client</h2></body>`), Options{
				Width: testViewport, Height: 800, Media: "print", Zoom: zoom,
				Sheets: []*css.Stylesheet{styles},
			})

			if err != nil {
				t.Fatal(err)
			}

			body := findBox(t, res, "body")
			title := findBox(t, res, "h1")

			if !near(body.y, 0) || !near(body.x, 6*zoom) {
				t.Errorf("body origin = (%.3f, %.3f), want (%.3f, 0)", body.x, body.y, 6*zoom)
			}
			wantTitleY := (6 + 13.5*0.67) * zoom

			if !near(title.y, wantTitleY) {
				t.Errorf("title top = %.3f, want %.3f including padding and its margin", title.y, wantTitleY)
			}
			client := findBox(t, res, "h2")

			if !near(client.y-title.y-title.height, 24*zoom) {
				t.Error("later heading lost its authored margin")
			}

			if !near(body.style.MarginTop, 6) || !near(body.style.PaddingTop, 6) {
				t.Error("print placement mutated the shared body style")
			}
		})
	}
}

func TestInitialPrintMarginBoundaries(t *testing.T) {
	t.Parallel()

	for _, testCase := range []struct {
		name, media, css, source, tag string
		height, wantY                 float64
	}{
		{"screen", "screen", "", `<body>Text</body>`, "body", 800, 6},
		{"unset-media", "", "", `<body>Text</body>`, "body", 800, 6},
		{"unpaginated", "print", "", `<body>Text</body>`, "body", 0, 6},
		{"keep", "print", `body { margin-break:keep }`, `<body>Text</body>`, "body", 800, 6},
		{"negative", "print", `body { margin-top:-4pt }`, `<body>Text</body>`, "body", 800, -4},
		{"leading-heading", "print", `body { margin:0 }`, `<body><h1>Title</h1></body>`, "h1", 800, 0},
		{"padding", "print", `body { margin:0; padding-top:5pt } h1 { margin-top:7pt }`,
			`<body><h1>Title</h1></body>`, "h1", 800, 12},
		{"cell-local-origin", "print", `body { margin:0 } table { border-spacing:0 }
			td { padding:0 } p { margin:9pt 0 0; line-height:12pt }`,
			`<body><table><tr><td><p>Cell</p></td></tr></table></body>`, "p", 800, 9},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			res, err := Layout(mustParse(t, testCase.source), Options{
				Width: testViewport, Height: testCase.height, Media: testCase.media,
				Sheets: []*css.Stylesheet{sheet(t, testCase.css)},
			})
			if err != nil {
				t.Fatal(err)
			}

			if got := findBox(t, res, testCase.tag).y; !near(got, testCase.wantY) {
				t.Errorf("top = %.3f, want %.3f", got, testCase.wantY)
			}
		})
	}
}
