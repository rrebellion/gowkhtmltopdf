package fonts

import (
	"encoding/binary"
	"errors"
	"math"
	"os"
	"testing"
)

func TestWOFF2SizeUint32(t *testing.T) {
	t.Parallel()

	for _, check := range []struct {
		name    string
		size    int64
		want    uint32
		wantErr bool
	}{
		{name: "zero", size: 0, want: 0, wantErr: false},
		{name: "positive", size: 1, want: 1, wantErr: false},
		{name: "maximum", size: math.MaxUint32, want: math.MaxUint32, wantErr: false},
		{name: "negative", size: -1, want: 0, wantErr: true},
		{name: "overflow", size: int64(math.MaxUint32) + 1, want: 0, wantErr: true},
	} {
		t.Run(check.name, func(t *testing.T) {
			t.Parallel()

			got, err := woff2SizeUint32(check.size)
			if check.wantErr {
				if !errors.Is(err, errWOFF2SFNTTooLarge) {
					t.Fatalf("error = %v, want %v", err, errWOFF2SFNTTooLarge)
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if got != check.want {
				t.Fatalf("size = %d, want %d", got, check.want)
			}
		})
	}
}

func TestDecodeWOFF2BundledFont(t *testing.T) {
	t.Parallel()

	const trueTypeFlavor = 0x00010000

	data, err := os.ReadFile("../../testdata/fonts/LiberationSans-Regular.woff2")
	if err != nil {
		t.Fatal(err)
	}

	decoded, err := DecodeWOFF2(data)
	if err != nil {
		t.Fatal(err)
	}

	if len(decoded) < sfntHeaderSize {
		t.Fatalf("SFNT is too short: %d bytes", len(decoded))
	}

	if got := binary.BigEndian.Uint32(decoded[:4]); got != trueTypeFlavor {
		t.Fatalf("SFNT flavor = %#x, want %#x", got, trueTypeFlavor)
	}
}
