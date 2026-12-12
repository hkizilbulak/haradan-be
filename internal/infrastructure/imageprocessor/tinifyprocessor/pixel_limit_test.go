package tinifyprocessor

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/png"
	"testing"

	"github.com/hkizilbulak/haradan-be/internal/domain/apperr"
)

// pngHeaderOnly builds a PNG whose IHDR declares w×h; DecodeConfig needs only
// the header, so this simulates a decompression bomb without allocating it.
func pngHeaderOnly(w, h uint32) []byte {
	var buf bytes.Buffer
	buf.Write([]byte("\x89PNG\r\n\x1a\n"))
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:4], w)
	binary.BigEndian.PutUint32(ihdr[4:8], h)
	ihdr[8] = 8 // bit depth
	ihdr[9] = 6 // RGBA
	chunk := append([]byte("IHDR"), ihdr...)
	_ = binary.Write(&buf, binary.BigEndian, uint32(len(ihdr)))
	buf.Write(chunk)
	_ = binary.Write(&buf, binary.BigEndian, crc32.ChecksumIEEE(chunk))
	return buf.Bytes()
}

func TestValidateRawImageRejectsTooManyPixels(t *testing.T) {
	_, err := validateRawImage(pngHeaderOnly(20000, 20000), "image/png")
	if err == nil {
		t.Fatal("expected oversized image to be rejected")
	}
	if ae, ok := apperr.As(err); !ok || ae.Kind != apperr.KindValidation {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestValidateRawImageAcceptsNormalImage(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 40, 30))); err != nil {
		t.Fatal(err)
	}
	meta, err := validateRawImage(buf.Bytes(), "image/png")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if meta.Width != 40 || meta.Height != 30 {
		t.Fatalf("got %dx%d", meta.Width, meta.Height)
	}
}
