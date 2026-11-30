// Package avatar — фото пользователя (раунд 5 п.10, решение пользователя 2026-11-26: в БД, через gRPC-шлюз).
// Своё фото меняет любой вошедший; id — только из сессии (чужое фото так не поменять).
// Смотреть фото может любой вошедший: оно в шапке и в списке пользователей.
package avatar

import (
	"context"
	"errors"
	"fmt"

	avatarModel "github.com/YerzhanAkhmetov/birthday/internal/domain/avatar/model"
	"github.com/YerzhanAkhmetov/birthday/internal/domain/common/session"
	"github.com/YerzhanAkhmetov/birthday/internal/errs"
	"github.com/YerzhanAkhmetov/birthday/internal/service/image"
	"github.com/YerzhanAkhmetov/birthday/internal/util"
)

// MaxUpload — картинка до пересборки (тело запроса — base64, оно на треть больше; лимит тела — в шлюзе).
const MaxUpload = 700 << 10

type AvatarServiceI interface {
	Get(ctx context.Context, userId int64) (*avatarModel.Main, bool, error)
	Set(ctx context.Context, userId int64, data []byte) (*avatarModel.Main, error)
	Delete(ctx context.Context, userId int64) error
}

type Usecase struct {
	avatars AvatarServiceI
}

func New(avatars AvatarServiceI) *Usecase {
	return &Usecase{avatars: avatars}
}

// Set — проверить картинку, пересобрать в JPEG 256×256, сохранить. Возвращает версию (мс времени изменения).
func (u *Usecase) Set(ctx context.Context, data []byte) (int64, error) {
	me, err := session.Require(ctx, session.RoleViewer)
	if err != nil {
		return 0, err
	}
	f := util.Fields{}
	var jpg []byte
	switch {
	case len(data) == 0:
		f["data"] = util.FieldRequired
	case len(data) > MaxUpload:
		f["data"] = util.FieldTooLong
	default:
		jpg, err = image.Avatar(data)
		if errors.Is(err, image.ErrNotImage) {
			f["data"] = util.FieldInvalid
		} else if err != nil {
			return 0, fmt.Errorf("image.Avatar: %w", err)
		}
	}
	if err = f.Err("Это не картинка или файл слишком большой"); err != nil {
		return 0, err
	}
	m, err := u.avatars.Set(ctx, me.Id, jpg)
	if err != nil {
		return 0, fmt.Errorf("avatars.Set: %w", err)
	}
	return m.UpdatedAt.UnixMilli(), nil
}

func (u *Usecase) Delete(ctx context.Context) error {
	me, err := session.Require(ctx, session.RoleViewer)
	if err != nil {
		return err
	}
	if err = u.avatars.Delete(ctx, me.Id); err != nil {
		return fmt.Errorf("avatars.Delete: %w", err)
	}
	return nil
}

// Get — фото пользователя userId (JPEG). Нет фото → ObjectNotFound (404).
func (u *Usecase) Get(ctx context.Context, userId int64) ([]byte, error) {
	if _, err := session.Require(ctx, session.RoleViewer); err != nil {
		return nil, err
	}
	m, found, err := u.avatars.Get(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("avatars.Get: %w", err)
	}
	if !found {
		return nil, errs.ObjectNotFound
	}
	return m.Data, nil
}
