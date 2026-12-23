package officialjoin

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"element-skin/backend/internal/model"
	"element-skin/backend/internal/redisstore"
	"element-skin/backend/internal/util"
)

func (s Service) RefreshPublicKeys(ctx context.Context) (model.YggdrasilPublicKeys, error) {
	base := strings.TrimRight(s.servicesBaseURL(), "/")
	status, body, err := s.getBody(ctx, base+"/publickeys")
	if err != nil {
		return model.YggdrasilPublicKeys{}, err
	}
	if status != http.StatusOK {
		return model.YggdrasilPublicKeys{}, fmt.Errorf("mojang publickeys returned status %d", status)
	}
	keys, err := util.ParseServicesPublicKeys(body)
	if err != nil {
		return model.YggdrasilPublicKeys{}, err
	}
	if s.Redis != nil {
		if err := s.Redis.SetOfficialPublicKeys(ctx, keys, redisstore.OfficialPublicKeysTTL); err != nil {
			return model.YggdrasilPublicKeys{}, err
		}
	}
	return keys, nil
}

func (s Service) RefreshIfEnabled(ctx context.Context) error {
	enabled, err := s.IsEnabled(ctx)
	if err != nil || !enabled {
		return err
	}
	_, err = s.RefreshPublicKeys(ctx)
	return err
}

func (s Service) PublicKeys(ctx context.Context) (model.YggdrasilPublicKeys, bool, error) {
	enabled, err := s.IsEnabled(ctx)
	if err != nil || !enabled {
		return model.YggdrasilPublicKeys{}, false, err
	}
	if s.Redis != nil {
		keys, err := s.Redis.GetOfficialPublicKeys(ctx)
		if err == nil && len(keys.ProfilePropertyKeys) > 0 {
			return keys, true, nil
		}
		if err != nil && !errors.Is(err, redisstore.ErrCacheMiss) {
			return model.YggdrasilPublicKeys{}, false, err
		}
	}
	keys, err := s.RefreshPublicKeys(ctx)
	if err != nil {
		return model.YggdrasilPublicKeys{}, false, nil
	}
	return keys, true, nil
}
