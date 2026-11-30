// Package image — фото пользователя: проверить, обрезать по центру в квадрат, уменьшить до 256×256
// и пересобрать в новый JPEG (решение 26: метаданные — GPS, модель телефона — и «довески» в файле отбрасываются).
// Фронт уже присылает JPEG 256×256, но доверять ему нельзя: запрос можно отправить и в обход сайта.
package image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	_ "image/gif" // декодеры форматов, которые принимаем
	"image/jpeg"
	_ "image/png"

	xdraw "golang.org/x/image/draw"
)

const (
	Size    = 256
	quality = 85
	// размеры до декодирования: «бомба» (маленький файл, огромная картинка) не съест память
	maxSide   = 8000
	maxPixels = 40_000_000
)

// ErrNotImage — не картинка (или формат, который не принимаем), или слишком большая по размерам.
var ErrNotImage = errors.New("not an image")

// Avatar — из присланных байт делает JPEG Size×Size.
func Avatar(data []byte) ([]byte, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxSide || cfg.Height > maxSide || cfg.Width*cfg.Height > maxPixels {
		return nil, ErrNotImage
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, ErrNotImage
	}

	// квадрат по центру
	b := src.Bounds()
	k := min(b.Dx(), b.Dy())
	crop := image.Rect(b.Min.X+(b.Dx()-k)/2, b.Min.Y+(b.Dy()-k)/2, 0, 0)
	crop.Max = crop.Min.Add(image.Pt(k, k))

	// белый фон — у PNG с прозрачностью в JPEG не будет чёрных пятен
	dst := image.NewRGBA(image.Rect(0, 0, Size, Size))
	xdraw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, xdraw.Src)
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, crop, xdraw.Over, nil)

	var out bytes.Buffer
	if err = jpeg.Encode(&out, dst, &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
