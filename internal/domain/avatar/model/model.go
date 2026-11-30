package model

import "time"

// Main — фото пользователя: JPEG 256×256, уже пересобранный (service/image).
type Main struct {
	UserId    int64
	Data      []byte
	UpdatedAt time.Time
}
