package bot

import "sync"

type UserStore interface {
	Lang(userID int64) (string, bool)
	SetLang(userID int64, lang string)
}

type MemoryStore struct {
	mu    sync.RWMutex
	langs map[int64]string
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{langs: make(map[int64]string)} }

func (s *MemoryStore) Lang(id int64) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	l, ok := s.langs[id]
	return l, ok
}

func (s *MemoryStore) SetLang(id int64, lang string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.langs[id] = lang
}
