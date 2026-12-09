package prepare

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/css"
	"github.com/rrebellion/gowkhtmltopdf/internal/pdf"
)

func TestMergeFontFacesSkipsGrtskPetaWebFont(t *testing.T) {
	t.Parallel()

	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))

	defer server.Close()

	sheet, err := css.Parse(`
		@font-face {
			font-family: "Grtsk Peta";
			src: url("` + server.URL + `/GrtskPeta-Regular.woff2") format("woff2");
		}
	`)
	if err != nil {
		t.Fatalf("parse stylesheet: %v", err)
	}

	registry := testResources(t).MergeFontFaces(
		t.Context(), pdf.NewRegistry(), []*css.Stylesheet{sheet}, 1, nil,
	)

	if requests.Load() != 0 {
		t.Errorf("Grtsk Peta web font requests = %d, want 0", requests.Load())
	}

	if registry.Lookup([]string{"Grtsk Peta"}, 400, false) != nil {
		t.Fatal("Grtsk Peta web font should not be registered")
	}
}
