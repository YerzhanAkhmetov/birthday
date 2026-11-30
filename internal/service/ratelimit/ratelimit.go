// Package ratelimit — «не больше N раз за окно» по ключу (IP). В памяти: при перезапуске сбрасывается,
// для общего лимита входа с IP этого хватает (блокировка «логин + IP» — в БД, решение 26).
package ratelimit

import (
	"sync"
	"time"
)

const maxKeys = 100_000 // не даём карте расти без конца

type window struct {
	start time.Time
	count int
}

type Limiter struct {
	mu     sync.Mutex
	limit  int
	period time.Duration
	keys   map[string]*window
}

func New(limit int, period time.Duration) *Limiter {
	return &Limiter{limit: limit, period: period, keys: map[string]*window{}}
}

// Allow — засчитывает попытку; false — лимит исчерпан.
func (l *Limiter) Allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	w, ok := l.keys[key]
	if !ok || now.Sub(w.start) >= l.period {
		if !ok && len(l.keys) >= maxKeys {
			l.cleanup(now)
		}
		l.keys[key] = &window{start: now, count: 1}
		return true
	}
	if w.count >= l.limit {
		return false
	}
	w.count++
	return true
}

func (l *Limiter) cleanup(now time.Time) {
	for k, w := range l.keys {
		if now.Sub(w.start) >= l.period {
			delete(l.keys, k)
		}
	}
	if len(l.keys) >= maxKeys { // всё свежее — сбрасываем целиком, чтобы не съесть память
		clear(l.keys)
	}
}
