package service

import (
	"context"
	"time"

	"github.com/YerzhanAkhmetov/birthday/internal/domain/notification/model"
)

type RepoDbI interface {
	TryLock(ctx context.Context) (func(), bool, error)
	Get(ctx context.Context, k model.Key) (*model.Log, bool, error)
	Claim(ctx context.Context, k model.Key, prevAttempts int) (bool, error)
	MarkSent(ctx context.Context, k model.Key, at time.Time) error
	GiveUp(ctx context.Context, k model.Key) error
}
