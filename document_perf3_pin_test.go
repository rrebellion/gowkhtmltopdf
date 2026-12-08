package gowkhtmltopdf_test

import (
	"bytes"
	"runtime"
	"testing"
	"time"

	"github.com/rrebellion/gowkhtmltopdf/internal/pdf"
)

const (
	// Measured with the canonical go.mod toolchain (Go 1.26.4). Go 1.27
	// changes DEFLATE output; exact compressed sizes are not portable across
	// Go versions. Run through make test or set GOTOOLCHAIN explicitly.
	perf3OutputBytesPin = 1595398
	perf3PageCountPin   = 500
)

// TestPerf3OutputBytesPin is the PERF3-03 equivalence pin for the 500-page
// report on the generic library path. Document.WritePDF builds convert.NewPDFRequest
// (document.go). HTML is the same report fixture the public benchmark uses
// (libraryBenchmarkReportHTML).
// The byte count pins the current pipeline. Check pages and text first so
// a stale size pin cannot hide missing report contents.
func TestPerf3OutputBytesPin(t *testing.T) {
	t.Parallel()

	document := libraryBenchmarkPDFDocument(perf3PageCountPin)
	document.Now = func() time.Time { return time.Unix(0, 0).UTC() }

	var output bytes.Buffer
	if err := document.WritePDF(t.Context(), &output); err != nil {
		t.Fatalf("Document.WritePDF: %v", err)
	}

	pdfBytes := output.Bytes()
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
		t.Fatal("output is missing the %PDF- header")
	}

	doc, err := pdf.ParseSemantic(pdfBytes)
	if err != nil {
		t.Fatalf("parse semantic PDF: %v", err)
	}

	if got := doc.PageCount(); got != perf3PageCountPin {
		t.Fatalf("page count = %d, want %d", got, perf3PageCountPin)
	}

	if err := validateLibraryPDFOutput(pdfBytes, perf3PageCountPin); err != nil {
		t.Fatalf("ordered text needles: %v", err)
	}

	if got := len(pdfBytes); got != perf3OutputBytesPin {
		t.Fatalf("output-bytes = %d, want %d (toolchain %s; page count and ordered text checks passed; use the go.mod toolchain via make test)",
			got, perf3OutputBytesPin, runtime.Version())
	}
}
