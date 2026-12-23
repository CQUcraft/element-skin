package redisstore

import (
	"context"
	"time"

	"element-skin/backend/internal/model"
)

const OfficialPublicKeysTTL = 24 * time.Hour

func (s *RedisStore) officialPublicKeysKey() string {
	return s.key("official_join", "publickeys")
}

func (s *RedisStore) SetOfficialPublicKeys(ctx context.Context, keys model.YggdrasilPublicKeys, ttl time.Duration) error {
	return s.setJSON(ctx, s.officialPublicKeysKey(), keys, ttl)
}

func (s *RedisStore) GetOfficialPublicKeys(ctx context.Context) (model.YggdrasilPublicKeys, error) {
	var keys model.YggdrasilPublicKeys
	if err := s.getJSON(ctx, s.officialPublicKeysKey(), &keys); err != nil {
		return model.YggdrasilPublicKeys{}, err
	}
	return keys, nil
}

func (s *RedisStore) DeleteOfficialPublicKeys(ctx context.Context) error {
	return s.client.Del(ctx, s.officialPublicKeysKey()).Err()
}
