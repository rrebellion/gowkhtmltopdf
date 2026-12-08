package layout

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rrebellion/gowkhtmltopdf/internal/pdf"
)

func TestRoundedFrameFragmentsStrokeEachCornerOnce(t *testing.T) {
	t.Parallel()

	for _, elliptical := range []bool{false, true} {
		t.Run(fmt.Sprintf("elliptical=%v", elliptical), func(t *testing.T) {
			source := Op{Kind: OpStrokeRect, X: 12, Y: 160, W: 120, H: 300, Width: 4, Radius: 8}
			if elliptical {
				source.Radius = 0
				source.RadiusTopLeft, source.RadiusTopRight = 8, 12
				source.RadiusBottomRight, source.RadiusBottomLeft = 16, 20
				source.RadiusTopLeftY, source.RadiusTopRightY = 5, 9
				source.RadiusBottomRightY, source.RadiusBottomLeftY = 13, 17
			}
			fragments := appendOpFragments(nil, source, 200)
			if len(fragments) != 3 {
				t.Fatalf("got %d fragments, want 3", len(fragments))
			}
			for i := range fragments {
				content := pdf.NewContent()
				drawStroke(content, &fragments[i], i, 200, PaintOptions{}, 220)
				data := string(content.Bytes())
				wantCurves, wantRuns := 2, 1
				if i == 1 {
					wantCurves, wantRuns = 0, 2
				}
				if got := strings.Count(data, " c\n"); got != wantCurves {
					t.Fatalf("page %d: %d corner arcs, want %d: %s", i, got, wantCurves, data)
				}
				if moves, strokes := strings.Count(data, " m\n"), strings.Count(data, "S\n"); moves != wantRuns || strokes != wantRuns {
					t.Fatalf("page %d: moves/strokes=%d/%d, want %d connected runs: %s", i, moves, strokes, wantRuns, data)
				}
				rx, ry := OpRadiiXY(&fragments[i])
				if i > 0 && (rx[0] != 0 || rx[1] != 0 || ry[0] != 0 || ry[1] != 0) {
					t.Fatalf("page %d: continuation acquired top corners: %v/%v", i, rx, ry)
				}
				if i < len(fragments)-1 && (rx[2] != 0 || rx[3] != 0 || ry[2] != 0 || ry[3] != 0) {
					t.Fatalf("page %d: continuation acquired bottom corners: %v/%v", i, rx, ry)
				}
			}
		})
	}
}

func TestRoundedMaskedStrokeHasOneRunPerConnectedSideGroup(t *testing.T) {
	t.Parallel()

	sides := [4]uint8{StrokeMaskTop, StrokeMaskRight, StrokeMaskBottom, StrokeMaskLeft}
	all := StrokeMaskTop | StrokeMaskRight | StrokeMaskBottom | StrokeMaskLeft
	for mask := uint8(1); mask <= all; mask++ {
		t.Run(fmt.Sprintf("mask=%d", mask), func(t *testing.T) {
			op := Op{
				Kind: OpStrokeRect, X: 12, Y: 16, W: 120, H: 80, Width: 4, StrokeMask: mask,
				RadiusTopLeft: 8, RadiusTopRight: 12, RadiusBottomRight: 16, RadiusBottomLeft: 20,
				RadiusTopLeftY: 5, RadiusTopRightY: 9, RadiusBottomRightY: 13, RadiusBottomLeftY: 17,
			}
			content := pdf.NewContent()
			drawStroke(content, &op, 0, 200, PaintOptions{}, 220)
			data := string(content.Bytes())
			wantCurves, wantRuns := 0, 0
			for i, side := range sides {
				if mask&side != 0 || mask&sides[(i+1)%len(sides)] != 0 {
					wantCurves++
				}
				previous := (i + len(sides) - 1) % len(sides)
				if mask&side != 0 && mask&sides[previous] == 0 {
					wantRuns++
				}
			}
			if mask == all {
				wantRuns = 1
			}
			if curves := strings.Count(data, " c\n"); curves != wantCurves {
				t.Fatalf("got %d arcs, want %d distinct corners: %s", curves, wantCurves, data)
			}
			if moves, strokes := strings.Count(data, " m\n"), strings.Count(data, "S\n"); moves != wantRuns || strokes != wantRuns {
				t.Fatalf("got %d moves/%d strokes, want %d runs: %s", moves, strokes, wantRuns, data)
			}
		})
	}
}

func TestRoundedPageFragmentUsesSharedInsetCenterline(t *testing.T) {
	t.Parallel()

	source := Op{Kind: OpStrokeRect, X: 12, Y: 160, W: 120, H: 100, Width: 4, Radius: 8}
	fragments := appendOpFragments(nil, source, 200)
	if len(fragments) != 2 {
		t.Fatalf("got %d fragments, want 2", len(fragments))
	}
	content := pdf.NewContent()
	drawStroke(content, &fragments[0], 0, 200, PaintOptions{}, 220)
	data := string(content.Bytes())
	for _, command := range []string{
		"14 22 m\n", // Left border centerline, not the outer box edge at x=12.
		"14 52 l\n", // The vertical rail meets the top-left arc exactly.
		"20 58 c\n", // Top-left arc ends on the top border centerline.
		"124 58 l\n",
		"130 52 c\n",
		"130 22 l\n",
	} {
		if !strings.Contains(data, command) {
			t.Fatalf("missing shared-centerline endpoint %q: %s", command, data)
		}
	}
}

func TestJoinedStrokeDoesNotInventInnerEllipseRadius(t *testing.T) {
	t.Parallel()

	content := pdf.NewContent()
	op := Op{
		Kind: OpStrokeRect, W: 120, H: 80, Width: 8,
		StrokeMask:    StrokeMaskTop | StrokeMaskLeft | StrokeMaskRight,
		RadiusTopLeft: 8, RadiusTopRight: 8, RadiusBottomRight: 8, RadiusBottomLeft: 8,
		RadiusTopLeftY: 3, RadiusTopRightY: 3, RadiusBottomRightY: 3, RadiusBottomLeftY: 3,
	}
	drawStroke(content, &op, 0, 200, PaintOptions{}, 220)
	if data := string(content.Bytes()); strings.Contains(data, " c\n") {
		t.Fatalf("a collapsed inner ellipse became a circular corner: %s", data)
	}
}
