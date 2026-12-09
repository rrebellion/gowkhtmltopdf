package css

import "testing"

func TestFontFaceParsesWeightDescriptor(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		descriptor string
		want       int
		wantSet    bool
	}{
		{name: "default", descriptor: "", wantSet: false},
		{name: "normal", descriptor: "normal", want: 400, wantSet: true},
		{name: "bold", descriptor: "bold", want: 700, wantSet: true},
		{name: "numeric", descriptor: "700", want: 700, wantSet: true},
		{name: "medium", descriptor: "500", want: 500, wantSet: true},
		{name: "unsupported range", descriptor: "500 700", wantSet: false},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			sheet := mustSheet(t, `@font-face { font-family: Example; src: url(example.woff2); `+
				`font-weight: `+testCase.descriptor+`; }`)
			if len(sheet.FontFaces) != 1 {
				t.Fatalf("got %d font faces, want 1", len(sheet.FontFaces))
			}

			face := sheet.FontFaces[0]
			if face.Weight != testCase.want || face.WeightSet != testCase.wantSet {
				t.Errorf("font-face weight = %d (set %v), want %d (set %v)",
					face.Weight, face.WeightSet, testCase.want, testCase.wantSet)
			}
		})
	}
}
