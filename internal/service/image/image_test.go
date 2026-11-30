package image

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func pngOf(w, h int) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for x := range w {
		for y := range h {
			img.Set(x, y, color.NRGBA{R: uint8(x), G: uint8(y), B: 200, A: 128})
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

func TestAvatar(t *testing.T) {
	tests := []struct {
		name string
		in   []byte
		ok   bool
	}{
		{"широкий png", pngOf(600, 300), true},
		{"маленький png — растягиваем", pngOf(40, 50), true},
		{"jpeg 256", func() []byte {
			var b bytes.Buffer
			_ = jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, 256, 256)), nil)
			return b.Bytes()
		}(), true},
		{"текст", []byte("hello, это не картинка"), false},
		{"пусто", nil, false},
		{"обрезанный png", pngOf(100, 100)[:60], false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := Avatar(tt.in)
			if !tt.ok {
				require.ErrorIs(t, err, ErrNotImage)
				return
			}
			require.NoError(t, err)
			cfg, format, err := image.DecodeConfig(bytes.NewReader(out))
			require.NoError(t, err)
			assert.Equal(t, "jpeg", format)
			assert.Equal(t, Size, cfg.Width)
			assert.Equal(t, Size, cfg.Height)
		})
	}
}

// «Бомба»: заголовок PNG обещает 20000×20000 — отказ до декодирования.
func TestAvatarHugeDimensions(t *testing.T) {
	var b bytes.Buffer
	require.NoError(t, png.Encode(&b, image.NewGray(image.Rect(0, 0, 1, 1))))
	data := b.Bytes()
	// IHDR: ширина и высота — байты 16..23
	copy(data[16:24], []byte{0, 0, 0x4e, 0x20, 0, 0, 0x4e, 0x20})
	_, err := Avatar(data)
	require.ErrorIs(t, err, ErrNotImage)
}
