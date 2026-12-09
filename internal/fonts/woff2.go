package fonts

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"

	"github.com/andybalholm/brotli"
	tdewolfffont "github.com/tdewolff/font"
)

const (
	woff2Signature  = "wOF2"
	woff2HeaderSize = 48

	woff2TagMask      = 0x3f
	woff2TagEscape    = 0x3f
	woff2TagSize      = 4 // explicit tag length in the table directory
	woff2VersionShift = 6
	// For glyf and loca, transform version 3 is the null transform; for every
	// other table version 0 is null. hmtx defines transform version 1.
	woff2NullTransformVersion = 3
	woff2HmtxTransformVersion = 1
	woff2MaxBase128Bytes      = 5
	woff2Base128HighBits      = 0xfe000000
	woff2Base128Mask          = 0x7f
	woff2Base128Shift         = 7
	woff2Base128Continuation  = 0x80
	woff2LocaTag              = "loca"
	woff2GlyfTag              = "glyf"
	woff2GlyfHeaderSize       = 36
	woff2GlyfFlagsEnd         = 4
	woff2MetadataOffsetField  = 28
	woff2PrivateOffsetField   = 40
	woff2OverlapStreamIndex   = 5
	woff2BitmapWordGlyphs     = 32
	woff2BitmapGlyphShift     = 5
	woff2BitmapByteShift      = 2
	woff2GlyfSegmentCapacity  = 9
)

var (
	errWOFF2TooShort      = errors.New("fonts: woff2 file too short")
	errWOFF2BadSignature  = errors.New("fonts: woff2 bad signature")
	errWOFF2TooManyTables = errors.New("fonts: woff2 too many tables")
	errWOFF2BadDirectory  = errors.New("fonts: woff2 bad table directory")
	errWOFF2SFNTTooLarge  = errors.New("fonts: woff2 reconstructed SFNT too large")
	errWOFF2BadTable      = errors.New("fonts: woff2 table empty or too large")
	errWOFF2CFF           = errors.New("fonts: woff2 CFF/OTTO not supported (TrueType outlines only)")
	errWOFF2Length        = errors.New("fonts: woff2 brotli output length mismatch")
)

// woff2KnownTags maps the 6-bit tag index from the WOFF2 specification.
//
//nolint:gochecknoglobals // immutable WOFF2 vocabulary
var woff2KnownTags = [woff2TagMask]string{
	"cmap", "head", "hhea", "hmtx", "maxp", "name", "OS/2", "post",
	"cvt ", "fpgm", "glyf", "loca", "prep", "CFF ", "VORG", "EBDT",
	"EBLC", "gasp", "hdmx", "kern", "LTSH", "PCLT", "VDMX", "vhea",
	"vmtx", "BASE", "GDEF", "GPOS", "GSUB", "EBSC", "JSTF", "MATH",
	"CBDT", "CBLC", "COLR", "CPAL", "SVG ", "sbix", "acnt", "avar",
	"bdat", "bloc", "bsln", "cvar", "fdsc", "feat", "fmtx", "fvar",
	"gvar", "hsty", "just", "lcar", "mort", "morx", "opbd", "prop",
	"trak", "Zapf", "Silf", "Glat", "Gloc", "Feat", "Sill",
}

// woff2Table is one WOFF2 table directory entry. Only untransformed tables
// reach the assembler, so the stored length equals origLength.
type woff2Table struct {
	tag                   string
	flags                 byte
	origLength            uint32
	transformLength       uint32
	transformed           bool
	transformLengthOffset int
	transformLengthSize   int
}

// decodeWOFF2Header validates the fixed WOFF2 header and returns the flavor,
// table count, and compressed data size.
func decodeWOFF2Header(data []byte) (uint32, int, uint32, error) {
	if len(data) < woff2HeaderSize {
		return 0, 0, 0, errWOFF2TooShort
	}

	if string(data[0:4]) != woff2Signature {
		return 0, 0, 0, errWOFF2BadSignature
	}

	flavor := binary.BigEndian.Uint32(data[4:8])
	if flavor == ottoFlavor {
		return 0, 0, 0, errWOFF2CFF
	}

	numTables := int(binary.BigEndian.Uint16(data[12:14]))
	if numTables <= 0 || numTables > maxTables {
		return 0, 0, 0, errWOFF2TooManyTables
	}

	totalSFNT := binary.BigEndian.Uint32(data[16:20])
	if totalSFNT == 0 || totalSFNT > maxSFNTSize {
		return 0, 0, 0, errWOFF2SFNTTooLarge
	}

	return flavor, numTables, binary.BigEndian.Uint32(data[20:24]), nil
}

// DecodeWOFF2 reconstructs a WOFF2 file into SFNT bytes. The local decoder
// handles null transforms; transformed glyf/loca/hmtx tables use the existing
// tdewolff decoder after local size and directory validation.
func DecodeWOFF2(data []byte) ([]byte, error) {
	flavor, numTables, compressedSize, err := decodeWOFF2Header(data)
	if err != nil {
		return nil, err
	}

	tables, dataOff, transformed, err := parseWOFF2Directory(data, numTables)
	if err != nil {
		return nil, err
	}

	compressedLen := int(compressedSize)
	if compressedLen > len(data)-dataOff {
		return nil, errWOFF2TooShort
	}

	if transformed {
		return decodeTransformedWOFF2(data, tables, dataOff, compressedLen)
	}

	var want uint64
	for _, table := range tables {
		want += uint64(table.origLength)
	}

	compressed := data[dataOff : dataOff+compressedLen]

	plain, err := decompressWOFF2(compressed, want)
	if err != nil {
		return nil, err
	}

	parts := splitWOFF2Tables(plain, tables)

	return assembleWOFF2SFNT(flavor, tables, parts)
}

func decodeTransformedWOFF2(data []byte, tables []woff2Table, dataOff, compressedLen int) ([]byte, error) {
	normalized, err := normalizeWOFF2GlyfTail(data, tables, dataOff, compressedLen)
	if err != nil {
		return nil, err
	}

	normalizedTables, normalizedOffset, _, err := parseWOFF2Directory(normalized, len(tables))
	if err != nil {
		return nil, fmt.Errorf("fonts: normalized woff2 directory: %w", err)
	}

	if normalizedOffset != dataOff {
		return nil, fmt.Errorf("fonts: normalized directory offset changed from %d to %d: %w",
			dataOff, normalizedOffset, errWOFF2BadDirectory)
	}

	if err := validateNormalizedWOFF2Tables(tables, normalizedTables); err != nil {
		return nil, err
	}

	decoded, err := tdewolfffont.ParseWOFF2(normalized)
	if err != nil {
		return nil, fmt.Errorf("fonts: woff2 transformed tables (directory validated): %w", err)
	}

	return decoded, nil
}

func validateNormalizedWOFF2Tables(tables, normalized []woff2Table) error {
	if len(tables) != len(normalized) {
		return errWOFF2BadDirectory
	}

	for index, table := range tables {
		after := normalized[index]
		if table.tag != after.tag || table.flags != after.flags || table.transformed != after.transformed {
			return fmt.Errorf(
				"fonts: normalized directory changed table %d (%s, flags %#02x to %s, flags %#02x): %w",
				index, table.tag, table.flags, after.tag, after.flags, errWOFF2BadDirectory,
			)
		}
	}

	return nil
}

// parseWOFF2Directory reads every table directory entry and returns the
// directory, the compressed-data offset, and whether any table is transformed.
func parseWOFF2Directory(data []byte, numTables int) ([]woff2Table, int, bool, error) {
	tables := make([]woff2Table, 0, numTables)
	transformed := false
	off := woff2HeaderSize

	var total uint64

	for range numTables {
		table, next, entryTransformed, err := parseWOFF2Entry(data, off)
		if err != nil {
			return nil, 0, false, fmt.Errorf(
				"fonts: woff2 directory entry %d at byte %d: %w",
				len(tables),
				off,
				err,
			)
		}

		tables = append(tables, table)
		transformed = transformed || entryTransformed
		off = next

		total += uint64(table.origLength)
		if total > maxSFNTSize {
			return nil, 0, false, errWOFF2SFNTTooLarge
		}
	}

	return tables, off, transformed, nil
}

// parseWOFF2Entry reads one flags byte, the tag, origLength, and the
// transformLength when the table carries a transform.
func parseWOFF2Entry(data []byte, off int) (woff2Table, int, bool, error) {
	if off >= len(data) {
		return woff2Table{}, 0, false, errWOFF2TooShort
	}

	flags := data[off]
	off++

	tag, off, err := woff2Tag(data, flags, off)
	if err != nil {
		return woff2Table{}, 0, false, err
	}

	orig, off, err := readUIntBase128(data, off)
	if err != nil {
		return woff2Table{}, 0, false, err
	}

	if orig == 0 || orig > maxTableLen {
		return woff2Table{}, 0, false, errWOFF2BadTable
	}

	transformed, err := woff2TableTransform(tag, flags>>woff2VersionShift)
	if err != nil {
		return woff2Table{}, 0, false, fmt.Errorf(
			"tag %q flags %#02x: %w",
			tag,
			flags,
			err,
		)
	}

	if transformed {
		return parseTransformedWOFF2Entry(data, off, tag, flags, orig)
	}

	return woff2Table{
		tag: tag, flags: flags, origLength: orig, transformLength: 0,
		transformed: false, transformLengthOffset: 0, transformLengthSize: 0,
	}, off, false, nil
}

func parseTransformedWOFF2Entry(
	data []byte, off int, tag string, flags byte, orig uint32,
) (woff2Table, int, bool, error) {
	// The transform length determines the table's compressed-stream size.
	lengthOffset := off

	transformLength, next, err := readUIntBase128(data, off)
	if err != nil {
		return woff2Table{}, 0, false, fmt.Errorf("%s transform length: %w", tag, err)
	}

	if tag == woff2LocaTag && transformLength != 0 {
		return woff2Table{}, 0, false, fmt.Errorf(
			"loca transform length is %d, want 0: %w", transformLength, errWOFF2BadDirectory,
		)
	}

	if tag != woff2LocaTag && transformLength == 0 {
		return woff2Table{}, 0, false, fmt.Errorf("%s transform length is zero: %w", tag, errWOFF2BadDirectory)
	}

	return woff2Table{
		tag: tag, flags: flags, origLength: orig, transformLength: transformLength,
		transformed: true, transformLengthOffset: lengthOffset, transformLengthSize: next - lengthOffset,
	}, next, true, nil
}

type woff2GlyfLocation struct {
	streamSize uint64
	offset     int
	length     uint32
	index      int
}

func locateWOFF2Glyf(tables []woff2Table) (woff2GlyfLocation, error) {
	location := woff2GlyfLocation{streamSize: 0, offset: -1, length: 0, index: -1}

	for index, table := range tables {
		tableLength := table.origLength
		if table.transformed {
			tableLength = table.transformLength
			if table.tag == woff2LocaTag {
				tableLength = 0
			}
		}

		if table.tag == woff2GlyfTag && table.transformed {
			location.index = index
			location.offset = int(location.streamSize)
			location.length = tableLength
		}

		location.streamSize += uint64(tableLength)

		if location.streamSize > maxSFNTSize {
			return woff2GlyfLocation{}, errWOFF2SFNTTooLarge
		}
	}

	return location, nil
}

// normalizeWOFF2GlyfTail pads transformed glyf substreams for a decoder that
// treats a successful read ending exactly at a stream boundary as EOF.
func normalizeWOFF2GlyfTail(data []byte, tables []woff2Table, dataOff, compressedLen int) ([]byte, error) {
	location, err := locateWOFF2Glyf(tables)
	if err != nil {
		return nil, err
	}

	if location.index < 0 {
		return data, nil
	}

	if location.offset < 0 {
		return nil, errWOFF2BadTable
	}

	if uint64(location.offset)+uint64(location.length) > location.streamSize ||
		location.length > maxTableLen-2 || location.streamSize > maxSFNTSize-2 {
		return nil, errWOFF2BadTable
	}

	compressed := data[dataOff : dataOff+compressedLen]

	stream, err := decompressWOFF2(compressed, location.streamSize)
	if err != nil {
		return nil, err
	}

	stream, growth, err := padWOFF2GlyfTail(stream, location)
	if err != nil {
		return nil, err
	}

	tables[location.index].transformLength += growth

	directory, err := normalizedWOFF2Directory(data, tables, dataOff)
	if err != nil {
		return nil, err
	}

	return assembleNormalizedWOFF2(data, directory, stream, dataOff, compressedLen)
}

func padWOFF2GlyfTail(stream []byte, location woff2GlyfLocation) ([]byte, uint32, error) {
	glyfEnd := location.offset + int(location.length)
	glyf := stream[location.offset:glyfEnd]

	if len(glyf) < woff2GlyfFlagsEnd {
		return nil, 0, errWOFF2BadTable
	}

	optionFlags := binary.BigEndian.Uint16(glyf[2:4])

	if optionFlags&^uint16(1) != 0 {
		return nil, 0, errWOFF2BadDirectory
	}

	if len(glyf) < woff2GlyfHeaderSize {
		return nil, 0, errWOFF2BadTable
	}

	paddedGlyf, err := padWOFF2GlyfStreams(glyf, binary.BigEndian.Uint16(glyf[4:6]))

	if err != nil {
		return nil, 0, err
	}

	growth, err := woff2SizeUint32(int64(len(paddedGlyf)) - int64(len(glyf)))

	if err != nil {
		return nil, 0, errWOFF2BadTable
	}

	if growth > maxTableLen-location.length ||
		location.streamSize+uint64(growth) > maxSFNTSize {
		return nil, 0, errWOFF2BadTable
	}

	paddedStream := make([]byte, 0, len(stream)+len(paddedGlyf)-len(glyf))
	paddedStream = append(paddedStream, stream[:location.offset]...)
	paddedStream = append(paddedStream, paddedGlyf...)
	paddedStream = append(paddedStream, stream[glyfEnd:]...)

	return paddedStream, growth, nil
}

func normalizedWOFF2Directory(data []byte, tables []woff2Table, dataOff int) ([]byte, error) {
	directory := append([]byte(nil), data[woff2HeaderSize:dataOff]...)

	for _, table := range tables {
		if table.transformed && table.tag == woff2GlyfTag {
			encodedLength := encodeWOFF2Base128(table.transformLength)
			if len(encodedLength) != table.transformLengthSize {
				return nil, fmt.Errorf(
					"fonts: glyf transform length encoding changed size (%d to %d bytes): %w",
					table.transformLengthSize,
					len(encodedLength),
					errWOFF2BadDirectory,
				)
			}

			start := table.transformLengthOffset - woff2HeaderSize
			copy(directory[start:start+len(encodedLength)], encodedLength)
		}
	}

	return directory, nil
}

func assembleNormalizedWOFF2(data, directory, stream []byte, dataOff, compressedLen int) ([]byte, error) {
	var recompressed bytes.Buffer

	writer := brotli.NewWriter(&recompressed)

	if _, err := writer.Write(stream); err != nil {
		return nil, fmt.Errorf("fonts: woff2 brotli: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("fonts: woff2 brotli: %w", err)
	}

	oldEnd := dataOff + compressedLen
	directoryDelta := len(directory) - (dataOff - woff2HeaderSize)
	delta := directoryDelta + recompressed.Len() - compressedLen
	newLength := len(data) + delta
	fileSize, err := woff2SizeUint32(int64(newLength))

	if err != nil {
		return nil, err
	}

	compressedSize, err := woff2SizeUint32(int64(recompressed.Len()))
	if err != nil {
		return nil, err
	}

	normalized := make([]byte, 0, newLength)
	normalized = append(normalized, data[:woff2HeaderSize]...)
	normalized = append(normalized, directory...)
	normalized = append(normalized, recompressed.Bytes()...)
	normalized = append(normalized, data[oldEnd:]...)
	binary.BigEndian.PutUint32(normalized[8:12], fileSize)
	binary.BigEndian.PutUint32(normalized[20:24], compressedSize)

	if err := adjustWOFF2Offset(normalized, woff2MetadataOffsetField, oldEnd, delta); err != nil {
		return nil, err
	}

	if err := adjustWOFF2Offset(normalized, woff2PrivateOffsetField, oldEnd, delta); err != nil {
		return nil, err
	}

	return normalized, nil
}

func padWOFF2GlyfStreams(glyf []byte, numGlyphs uint16) ([]byte, error) {
	if len(glyf) < woff2GlyfHeaderSize {
		return nil, errWOFF2BadTable
	}

	sizes := [7]uint32{
		binary.BigEndian.Uint32(glyf[8:12]),
		binary.BigEndian.Uint32(glyf[12:16]),
		binary.BigEndian.Uint32(glyf[16:20]),
		binary.BigEndian.Uint32(glyf[20:24]),
		binary.BigEndian.Uint32(glyf[24:28]),
		binary.BigEndian.Uint32(glyf[28:32]),
		binary.BigEndian.Uint32(glyf[32:36]),
	}
	bitmapSize := ((uint32(numGlyphs) + woff2BitmapWordGlyphs - 1) >> woff2BitmapGlyphShift) << woff2BitmapByteShift

	if sizes[woff2OverlapStreamIndex] < bitmapSize {
		return nil, errWOFF2BadTable
	}

	offset := uint64(woff2GlyfHeaderSize)
	segments := make([][]byte, 0, woff2GlyfSegmentCapacity)

	for index, size := range sizes {
		if index == woff2OverlapStreamIndex {
			if offset+uint64(bitmapSize) > uint64(len(glyf)) {
				return nil, errWOFF2BadTable
			}

			segments = append(segments, glyf[offset:offset+uint64(bitmapSize)])
			offset += uint64(bitmapSize)
			size -= bitmapSize
		}

		if offset+uint64(size) > uint64(len(glyf)) {
			return nil, errWOFF2BadTable
		}

		segment := glyf[offset : offset+uint64(size)]
		segment, sizes[index] = padWOFF2GlyfSegment(segment, size, index)

		segments = append(segments, segment)
		offset += uint64(size)
	}

	segments, err := finishWOFF2GlyfSegments(glyf, segments, offset, bitmapSize)
	if err != nil {
		return nil, err
	}

	return assemblePaddedWOFF2Glyf(glyf, sizes, segments), nil
}

func assemblePaddedWOFF2Glyf(glyf []byte, sizes [7]uint32, segments [][]byte) []byte {
	padded := append([]byte(nil), glyf[:woff2GlyfHeaderSize]...)
	for index, size := range sizes {
		binary.BigEndian.PutUint32(padded[8+index*sfntWordSize:12+index*sfntWordSize], size)
	}

	for _, segment := range segments {
		padded = append(padded, segment...)
	}

	padded = append(padded, 0)

	return padded
}

func padWOFF2GlyfSegment(segment []byte, size uint32, index int) ([]byte, uint32) {
	if index == 0 {
		return segment, size
	}

	return append(append([]byte(nil), segment...), 0), size + 1
}

func finishWOFF2GlyfSegments(glyf []byte, segments [][]byte, offset uint64, bitmapSize uint32) ([][]byte, error) {
	optionFlags := binary.BigEndian.Uint16(glyf[2:4])
	if optionFlags&1 != 0 {
		if offset+uint64(bitmapSize) > uint64(len(glyf)) {
			return nil, errWOFF2BadTable
		}

		segments = append(segments, glyf[offset:offset+uint64(bitmapSize)])
		offset += uint64(bitmapSize)
	}

	if offset > uint64(len(glyf)) {
		return nil, errWOFF2BadTable
	}

	return append(segments, glyf[offset:]), nil
}

func encodeWOFF2Base128(value uint32) []byte {
	var encoded [5]byte
	index := len(encoded) - 1
	encoded[index] = byte(value & woff2Base128Mask)
	value >>= woff2Base128Shift

	for value > 0 {
		index--
		encoded[index] = byte(value&woff2Base128Mask) | woff2Base128Continuation
		value >>= woff2Base128Shift
	}

	return encoded[index:]
}

func adjustWOFF2Offset(data []byte, offsetField, oldEnd, delta int) error {
	offset := binary.BigEndian.Uint32(data[offsetField : offsetField+4])
	if offset == 0 {
		return nil
	}

	if oldEnd < 0 || int64(offset) < int64(oldEnd) {
		return errWOFF2BadDirectory
	}

	adjusted := int64(offset) + int64(delta)
	if adjusted < 0 || adjusted > int64(^uint32(0)) {
		return errWOFF2BadDirectory
	}

	binary.BigEndian.PutUint32(data[offsetField:offsetField+4], uint32(adjusted))

	return nil
}

// woff2SizeUint32 checks an untrusted size before writing a WOFF2 uint32 field.
func woff2SizeUint32(value int64) (uint32, error) {
	if value < 0 || value > math.MaxUint32 {
		return 0, errWOFF2SFNTTooLarge
	}

	return uint32(value), nil
}

// woff2TableTransform reports whether the table's version selects a transform.
// glyf and loca use version 3 as the null transform, hmtx uses version 1, and
// every other table must use version 0.
func woff2TableTransform(tag string, version byte) (bool, error) {
	switch tag {
	case woff2GlyfTag, woff2LocaTag:
		return version != woff2NullTransformVersion, nil
	case "hmtx":
		if version != 0 && version != woff2HmtxTransformVersion {
			return false, errWOFF2BadDirectory
		}

		return version != 0, nil
	default:
		if version != 0 {
			return false, errWOFF2BadDirectory
		}

		return false, nil
	}
}

// woff2Tag resolves the known-tag index or reads the explicit 4-byte tag.
func woff2Tag(data []byte, flags byte, off int) (string, int, error) {
	idx := flags & woff2TagMask
	if idx != woff2TagEscape {
		return woff2KnownTags[idx], off, nil
	}

	if off+woff2TagSize > len(data) {
		return "", 0, errWOFF2TooShort
	}

	return string(data[off : off+woff2TagSize]), off + woff2TagSize, nil
}

// readUIntBase128 decodes the WOFF2 variable-length unsigned integer.
func readUIntBase128(data []byte, off int) (uint32, int, error) {
	var value uint32

	for idx := range woff2MaxBase128Bytes {
		if off+idx >= len(data) {
			return 0, 0, errWOFF2TooShort
		}

		current := data[off+idx]
		if idx == 0 && current == 0x80 {
			return 0, 0, errWOFF2BadDirectory
		}

		if value&woff2Base128HighBits != 0 {
			return 0, 0, errWOFF2BadDirectory
		}

		value = value<<woff2Base128Shift | uint32(current&woff2Base128Mask)

		if current&0x80 == 0 {
			return value, off + idx + 1, nil
		}
	}

	return 0, 0, errWOFF2BadDirectory
}

// decompressWOFF2 Brotli-decodes the table block, capping the output at the
// declared original table sizes.
func decompressWOFF2(compressed []byte, want uint64) ([]byte, error) {
	reader := brotli.NewReader(bytes.NewReader(compressed))
	limited := io.LimitReader(reader, int64(want)+1) //nolint:gosec // want is capped by maxSFNTSize

	plain, err := io.ReadAll(limited)
	if err != nil {
		return nil, fmt.Errorf("fonts: woff2 brotli: %w", err)
	}

	if uint64(len(plain)) != want {
		return nil, errWOFF2Length
	}

	return plain, nil
}

// splitWOFF2Tables cuts the decompressed block into tables in directory order.
// Untransformed tables store origLength bytes each.
func splitWOFF2Tables(plain []byte, tables []woff2Table) [][]byte {
	parts := make([][]byte, len(tables))
	off := 0

	for i, table := range tables {
		end := off + int(table.origLength)
		parts[i] = plain[off:end]
		off = end
	}

	return parts
}
