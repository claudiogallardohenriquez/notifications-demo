package quota

import (
	"sync"
	"time"
)

type Store struct {
	mu    sync.Mutex
	day   string
	limit int32
	used  map[string]int32
	users map[string]bool
}

func NewStore(limit int32, users []string) *Store {
	registered := make(map[string]bool, len(users))
	for _, user := range users {
		registered[user] = true
	}
	return &Store{limit: limit, used: make(map[string]int32), users: registered}
}

// HasUser permits any user when no demo allowlist is configured.
func (s *Store) HasUser(userID string) bool {
	return len(s.users) == 0 || s.users[userID]
}

// Reserve atomically consumes one daily quota slot for the user.
func (s *Store) Reserve(userID string, now time.Time) (remaining, limit int32, allowed bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	day := now.UTC().Format("2006-01-02")
	if day != s.day {
		s.day = day
		s.used = make(map[string]int32)
	}
	if s.used[userID] >= s.limit {
		return 0, s.limit, false
	}
	s.used[userID]++
	return s.limit - s.used[userID], s.limit, true
}
