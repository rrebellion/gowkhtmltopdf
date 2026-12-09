package layout

import (
	"fmt"
	"math"
	"testing"
)

//nolint:cyclop // Validate each border edge at several zoom factors in one contract.
func TestSeparateTableBorderStripsInsideBox(t *testing.T) {
	t.Parallel()

	for _, zoom := range []float64{0.8, 1, 1.25} {
		t.Run(fmt.Sprint(zoom), func(t *testing.T) {
			t.Parallel()

			engine := &engine{ctx: t.Context(), scale: zoom}
			style := ResolvedStyle{
				BorderTop:    border{Width: 3, PaintWidth: 2.25, Style: "solid"},
				BorderRight:  border{Width: 1, PaintWidth: 0.75, Style: "solid"},
				BorderBottom: border{Width: 4, PaintWidth: 3, Style: "solid"},
				BorderLeft:   border{Width: 2, PaintWidth: 1.5, Style: "solid"},
			}
			engine.emitBorders(style, 10, 20, 100, 40)

			if len(engine.ops) != 4 {
				t.Fatalf("got %d border operations, want four", len(engine.ops))
			}

			for sideIndex, operation := range engine.ops {
				lineX, lineY, lineWidth, lineHeight, strokeWidth := operation.PaintLineGeometry()
				var edge, want float64

				switch sideIndex {
				case 0:
					edge, want = lineY-strokeWidth/2, 20
				case 1:
					edge, want = lineX+strokeWidth/2, 110
				case 2:
					edge, want = lineY+strokeWidth/2, 60
				case 3:
					edge, want = lineX-strokeWidth/2, 10
				}

				if math.Abs(edge-want) > 1e-9 {
					t.Errorf("side %d outer edge %.3f, want %.3f", sideIndex, edge, want)
				}

				if sideIndex%2 == 1 && (lineY != 20 || lineHeight != 40 || lineWidth != 0) {
					t.Errorf("vertical side shortened: y=%.3f h=%.3f w=%.3f",
						lineY, lineHeight, lineWidth)
				}
			}
		})
	}
}
