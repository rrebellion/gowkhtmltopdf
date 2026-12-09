package prepare

import (
	"io"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
	"github.com/rrebellion/gowkhtmltopdf/internal/pdf"
)

func TestMergeFontFacesUsesDeclaredWeight(t *testing.T) {
	t.Parallel()

	uri := dataURL("font/ttf", readFontAsset(t))
	sheet, err := css.Parse(`
		@font-face {
			font-family: DeclaredWeight;
			src: url(` + uri + `);
			font-weight: 400;
		}
		@font-face {
			font-family: DeclaredWeight;
			src: url(` + uri + `);
			font-weight: 700;
		}
	`)

	if err != nil {
		t.Fatalf("parse stylesheet: %v", err)
	}

	registry := testResources(t).MergeFontFaces(
		t.Context(), pdf.NewRegistry(), []*css.Stylesheet{sheet}, 1, io.Discard,
	)
	regular := registry.Lookup([]string{"DeclaredWeight"}, 400, false)
	bold := registry.Lookup([]string{"DeclaredWeight"}, 700, false)

	if regular == nil || bold == nil {
		t.Fatalf("font lookup returned nil: regular=%v bold=%v", regular != nil, bold != nil)
	}

	if regular == bold {
		t.Fatal("regular and bold descriptors resolved to the same face")
	}

	if regular.Bold() {
		t.Fatal("400 descriptor resolved to a bold face")
	}

	if !bold.Bold() {
		t.Fatal("700 descriptor did not mark the selected face bold")
	}
}
