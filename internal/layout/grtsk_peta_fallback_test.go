package layout

import (
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
	"github.com/rrebellion/gowkhtmltopdf/internal/html"
)

func TestGrtskPetaUsesBundledLiberationFaces(t *testing.T) {
	t.Parallel()

	root, err := html.Parse(`<html><body><p>regular <strong>bold</strong></p></body></html>`)
	if err != nil {
		t.Fatal(err)
	}
	sheet := sheet(t, `body { font-family: "Grtsk Peta"; }`)

	res, err := Layout(root, Options{
		Width: 400, Height: 200, Sheets: []*css.Stylesheet{sheet},
	})
	if err != nil {
		t.Fatal(err)
	}

	var regular, bold bool
	for _, op := range res.Ops {
		if op.Kind != OpText || op.Font == nil {
			continue
		}
		switch op.Font.PostScriptName {
		case "LiberationSans":
			regular = true
		case "LiberationSans-Bold":
			bold = true
			if !op.Bold {
				t.Error("bold face text op lacks the Bold flag")
			}
		}
	}
	if !regular || !bold {
		t.Fatalf("bundled Liberation faces missing: regular=%v bold=%v", regular, bold)
	}
}
