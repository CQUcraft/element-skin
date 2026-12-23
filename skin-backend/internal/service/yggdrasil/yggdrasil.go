package yggdrasil

import (
	"element-skin/backend/internal/config"
	"element-skin/backend/internal/database"
	"element-skin/backend/internal/redisstore"
	officialjoinsvc "element-skin/backend/internal/service/officialjoin"
	settingssvc "element-skin/backend/internal/service/settings"
	"element-skin/backend/internal/util"
)

type Yggdrasil struct {
	DB           *database.DB
	Cfg          config.Config
	Redis        redisstore.Store
	Signer       *Signer
	Settings     settingssvc.Settings
	OfficialJoin *officialjoinsvc.Service
}

func New(db *database.DB, cfg config.Config, redis redisstore.Store, settings settingssvc.Settings) (Yggdrasil, error) {
	signer, err := NewSigner(cfg)
	if err != nil {
		return Yggdrasil{}, err
	}
	return Yggdrasil{DB: db, Cfg: cfg, Redis: redis, Signer: signer, Settings: settings}, nil
}

func yggErr(status int, code, msg string) error {
	return util.YggError{Status: status, Code: code, Message: msg}
}

func (y Yggdrasil) signer() (*Signer, error) {
	if y.Signer != nil {
		return y.Signer, nil
	}
	return NewSigner(y.Cfg)
}

func (y Yggdrasil) settings() settingssvc.Settings {
	return y.Settings
}

func (y Yggdrasil) officialJoin() officialjoinsvc.Service {
	if y.OfficialJoin != nil {
		return *y.OfficialJoin
	}
	redis := y.Redis
	if redis == nil {
		redis = y.Settings.Redis
	}
	return officialjoinsvc.Service{DB: y.DB, Redis: redis}
}

func (y Yggdrasil) publicTextureBaseURL() string {
	if y.Cfg.SiteURL != "" {
		return y.Cfg.SiteURL
	}
	return y.Cfg.APIURL
}
