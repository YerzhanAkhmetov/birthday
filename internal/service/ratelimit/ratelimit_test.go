package ratelimit

import (
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var t0 = time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

// step — одна попытка: ключ, через сколько от t0, что ждём.
type step struct {
	Key  string
	At   time.Duration
	Want bool
}

// TestAllow — «не больше N раз за окно» по ключу (лимит входа с IP: 10 в минуту).
func TestAllow(t *testing.T) {
	cases := []struct {
		Name  string
		Limit int
		Steps []step
	}{
		// ---- в пределах окна ----
		{"3 из 3 — можно, 4-я — нет", 3, []step{
			{"ip", 0, true}, {"ip", time.Second, true}, {"ip", 2 * time.Second, true}, {"ip", 3 * time.Second, false},
		}},
		{"отказ не сдвигает окно: после отказа и до конца окна — всё ещё нет", 2, []step{
			{"ip", 0, true}, {"ip", 0, true}, {"ip", 30 * time.Second, false}, {"ip", 59 * time.Second, false},
		}},

		// ---- новое окно ----
		{"ровно через минуту — новое окно", 2, []step{
			{"ip", 0, true}, {"ip", 0, true}, {"ip", time.Minute - time.Nanosecond, false}, {"ip", time.Minute, true},
		}},
		{"в новом окне снова N", 2, []step{
			{"ip", 0, true}, {"ip", 0, true}, {"ip", time.Minute, true}, {"ip", time.Minute, true}, {"ip", time.Minute, false},
		}},

		// ---- ключи независимы ----
		{"другой IP не задет", 1, []step{
			{"1.1.1.1", 0, true}, {"1.1.1.1", 0, false}, {"2.2.2.2", 0, true}, {"2.2.2.2", 0, false},
		}},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			l := New(c.Limit, time.Minute)
			for i, s := range c.Steps {
				assert.Equal(t, s.Want, l.Allow(s.Key, t0.Add(s.At)), "попытка %d (%s, +%v)", i+1, s.Key, s.At)
			}
		})
	}
}

// TestAllow_Concurrent — одновременные попытки с одного IP: пропускаем ровно limit (гонку ловит go test -race).
func TestAllow_Concurrent(t *testing.T) {
	const limit, tries = 10, 200
	l := New(limit, time.Minute)
	var ok atomic.Int32
	var wg sync.WaitGroup
	for range tries {
		wg.Go(func() {
			if l.Allow("ip", t0) {
				ok.Add(1)
			}
		})
	}
	wg.Wait()
	assert.EqualValues(t, limit, ok.Load())
}

// TestAllow_MemoryBound — карта ключей не растёт без конца: при переполнении старые окна чистятся,
// а если все свежие — карта сбрасывается целиком.
func TestAllow_MemoryBound(t *testing.T) {
	cases := []struct {
		Name     string
		NewAt    time.Duration // когда приходит ключ сверх предела
		WantKeys int           // сколько ключей осталось
	}{
		{"все старые окна истекли — остаётся только новый ключ", time.Minute, 1},
		{"все окна свежие — сброс целиком, остаётся новый", time.Second, 1},
	}
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			l := New(5, time.Minute)
			for i := range maxKeys {
				l.Allow(strconv.Itoa(i), t0)
			}
			require.Len(t, l.keys, maxKeys)
			assert.True(t, l.Allow("new", t0.Add(c.NewAt)))
			assert.Len(t, l.keys, c.WantKeys)
		})
	}
}
