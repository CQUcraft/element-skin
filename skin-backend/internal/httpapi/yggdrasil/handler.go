package yggdrasil

import (
	"net/http"

	"element-skin/backend/internal/config"
	"element-skin/backend/internal/database"
	"element-skin/backend/internal/redisstore"
	fallbacksvc "element-skin/backend/internal/service/fallback"
	officialjoinsvc "element-skin/backend/internal/service/officialjoin"
	profilesvc "element-skin/backend/internal/service/profile"
	settingssvc "element-skin/backend/internal/service/settings"
	texturesvc "element-skin/backend/internal/service/texture"
	yggpkg "element-skin/backend/internal/service/yggdrasil"
)

type Handler struct {
	profiles     profilesvc.Service
	textures     texturesvc.LibraryService
	uploads      texturesvc.UploadService
	officialJoin officialjoinsvc.Service
	fallback     fallbacksvc.Fallback
	ygg          yggpkg.Yggdrasil
}

func New(cfg config.Config, db *database.DB, redis redisstore.Store, settings settingssvc.Settings, ygg yggpkg.Yggdrasil) Handler {
	return NewWithHTTPClient(cfg, db, redis, settings, ygg, nil)
}

func NewWithHTTPClient(cfg config.Config, db *database.DB, redis redisstore.Store, settings settingssvc.Settings, ygg yggpkg.Yggdrasil, client *http.Client) Handler {
	ygg.Redis = redis
	ygg.Settings = settings
	officialJoin := officialjoinsvc.Service{DB: db, Redis: redis, Client: client}
	if ygg.OfficialJoin != nil {
		officialJoin = *ygg.OfficialJoin
		if officialJoin.DB == nil {
			officialJoin.DB = db
		}
		if officialJoin.Redis == nil {
			officialJoin.Redis = redis
		}
		if officialJoin.Client == nil {
			officialJoin.Client = client
		}
	}
	ygg.OfficialJoin = &officialJoin
	return Handler{
		profiles:     profilesvc.Service{DB: db, Settings: settings},
		textures:     texturesvc.LibraryService{DB: db, Settings: settings},
		uploads:      texturesvc.UploadService{DB: db, TexturesDir: cfg.TexturesDir},
		officialJoin: officialJoin,
		fallback:     fallbacksvc.Fallback{DB: db, Redis: redis, Settings: settings, Client: client},
		ygg:          ygg,
	}
}
