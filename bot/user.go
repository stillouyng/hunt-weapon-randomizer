package bot

import (
	"hunt-showdown/bot_types"
	"sync"
)

type UserStore interface {
	Lang(userID int64) (string, bool)
	SetLang(userID int64, lang string)
	Config(userID int64) (bot_types.UserGenerationConfig, bool)
	SwitchConfigKnife(userID int64)
	SwitchConfigAid(userID int64)
	SwitchConfigQuartermaster(userID int64)
}

type MemoryStore struct {
	mu      sync.RWMutex
	langs   map[int64]string
	configs map[int64]bot_types.UserGenerationConfig
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{langs: make(map[int64]string), configs: make(map[int64]bot_types.UserGenerationConfig)}
}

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

func (s *MemoryStore) Config(id int64) (bot_types.UserGenerationConfig, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, ok := s.configs[id]
	if !ok {
		config := DefaultUserGenerationConfig()
		s.configs[id] = config
		return config, true
	}
	return c, ok
}

func (s *MemoryStore) SwitchConfigKnife(id int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	config := s.configs[id]
	config.Knife = !config.Knife
	s.configs[id] = config
}

func (s *MemoryStore) SwitchConfigAid(id int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	config := s.configs[id]
	config.FirstAid = !config.FirstAid
	s.configs[id] = config
}

func (s *MemoryStore) SwitchConfigQuartermaster(userID int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	config := s.configs[userID]
	config.Quartermaster = !config.Quartermaster
	s.configs[userID] = config
}

func DefaultUserGenerationConfig() bot_types.UserGenerationConfig {
	return bot_types.UserGenerationConfig{
		Knife:         true,
		FirstAid:      true,
		Quartermaster: false,
	}
}
