package redisstore

import (
	"context"
	"encoding/json"
	"time"

	"element-skin/backend/internal/model"
)

func (s *MemoryStore) officialPublicKeysKey() string {
	return s.key("official_join", "publickeys")
}

func (s *MemoryStore) SetOfficialPublicKeys(_ context.Context, keys model.YggdrasilPublicKeys, ttl time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.set(s.officialPublicKeysKey(), keys, ttl)
}

func (s *MemoryStore) GetOfficialPublicKeys(_ context.Context) (model.YggdrasilPublicKeys, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	value, err := s.get(s.officialPublicKeysKey())
	if err != nil {
		return model.YggdrasilPublicKeys{}, err
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return model.YggdrasilPublicKeys{}, err
	}
	var keys model.YggdrasilPublicKeys
	if err := json.Unmarshal(encoded, &keys); err != nil {
		return model.YggdrasilPublicKeys{}, err
	}
	return keys, nil
}

func (s *MemoryStore) DeleteOfficialPublicKeys(_ context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Err != nil {
		return s.Err
	}
	delete(s.items, s.officialPublicKeysKey())
	return nil
}
