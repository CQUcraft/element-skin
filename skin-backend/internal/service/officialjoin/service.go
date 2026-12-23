package officialjoin

import (
	"context"
	"errors"
	"net/http"
	"time"

	"element-skin/backend/internal/database"
	officialstore "element-skin/backend/internal/database/officialprofile"
	permissiondb "element-skin/backend/internal/database/permission"
	"element-skin/backend/internal/model"
	"element-skin/backend/internal/permission"
	"element-skin/backend/internal/redisstore"
	identitysvc "element-skin/backend/internal/service/identity"
	"element-skin/backend/internal/util"
)

const (
	DefaultSessionBaseURL     = "https://sessionserver.mojang.com"
	DefaultServicesBaseURL    = "https://api.minecraftservices.com"
	OfficialSkinDomain        = "textures.minecraft.net"
	PublicKeysRefreshInterval = time.Hour
)

var (
	siteSettingsReadPermission   = permission.MustDefinitionByCode("site_settings.read.any")
	siteSettingsUpdatePermission = permission.MustDefinitionByCode("site_settings.update.any")
	yggJoinPermission            = permission.MustDefinitionByCode("yggdrasil_server.join.bound_profile")
	yggHasJoinedPermission       = permission.MustDefinitionByCode("yggdrasil_server.hasjoined.bound_profile")
)

type PolicyStore interface {
	Get(context.Context) (model.OfficialJoinPolicy, error)
	Update(context.Context, model.OfficialJoinPolicy) error
}

type JoinAuthorizationLookup interface {
	GetJoinAuthorizationByRemoteUUID(context.Context, string) (*officialstore.JoinAuthorization, error)
}

type UserActorResolver interface {
	ActorForUser(context.Context, string, permissiondb.EffectiveOptions) (permission.Actor, error)
}

type ProviderStatusChecker interface {
	HasEnabledProviderByAdapter(context.Context, string) (bool, error)
}

type PolicyInput struct {
	Enabled                bool `json:"enabled"`
	RequireEnabledProvider bool `json:"require_enabled_provider"`
}

type PolicyStatus struct {
	Enabled                     bool  `json:"enabled"`
	RequireEnabledProvider      bool  `json:"require_enabled_provider"`
	UpdatedAt                   int64 `json:"updated_at"`
	HasEnabledMicrosoftProvider bool  `json:"has_enabled_microsoft_provider"`
	PublicKeysReady             bool  `json:"public_keys_ready"`
}

type Service struct {
	DB              *database.DB
	Redis           redisstore.Store
	Client          *http.Client
	SessionBaseURL  string
	ServicesBaseURL string
	PolicyStore     PolicyStore
	AuthLookup      JoinAuthorizationLookup
	ActorResolver   UserActorResolver
	ProviderStatus  ProviderStatusChecker
}

func (s Service) ReadPolicy(ctx context.Context, actor permission.Actor) (PolicyStatus, error) {
	if err := actor.Require(siteSettingsReadPermission); err != nil {
		return PolicyStatus{}, permissionDenied()
	}
	return s.policyStatus(ctx)
}

func (s Service) UpdatePolicy(ctx context.Context, actor permission.Actor, input PolicyInput) (PolicyStatus, error) {
	if err := actor.Require(siteSettingsUpdatePermission); err != nil {
		return PolicyStatus{}, permissionDenied()
	}
	policy := model.OfficialJoinPolicy{
		Enabled:                input.Enabled,
		RequireEnabledProvider: input.RequireEnabledProvider,
		UpdatedAt:              database.NowMS(),
	}
	if err := s.policyStore().Update(ctx, policy); err != nil {
		return PolicyStatus{}, err
	}
	if s.Redis != nil {
		if err := s.Redis.InvalidatePublicSettings(ctx); err != nil {
			return PolicyStatus{}, err
		}
		if policy.Enabled {
			_, _ = s.RefreshPublicKeys(ctx)
		} else if err := s.Redis.DeleteOfficialPublicKeys(ctx); err != nil {
			return PolicyStatus{}, err
		}
	}
	return s.policyStatus(ctx)
}

func (s Service) RefreshPublicKeysAsAdmin(ctx context.Context, actor permission.Actor) (PolicyStatus, error) {
	if err := actor.Require(siteSettingsUpdatePermission); err != nil {
		return PolicyStatus{}, permissionDenied()
	}
	if _, err := s.RefreshPublicKeys(ctx); err != nil {
		return PolicyStatus{}, util.HTTPError{
			Status:    http.StatusBadGateway,
			Object:    "official_public_keys",
			Operation: "fetch",
			Reason:    "unavailable",
		}
	}
	return s.policyStatus(ctx)
}

func (s Service) IsEnabled(ctx context.Context) (bool, error) {
	store := s.policyStore()
	if store == nil {
		return false, nil
	}
	policy, err := store.Get(ctx)
	if err != nil {
		return false, err
	}
	return policy.Enabled, nil
}

func (s Service) policyStatus(ctx context.Context) (PolicyStatus, error) {
	policy, err := s.policyStore().Get(ctx)
	if err != nil {
		return PolicyStatus{}, err
	}
	hasMicrosoft, err := s.hasEnabledMicrosoftProvider(ctx)
	if err != nil {
		return PolicyStatus{}, err
	}
	keysReady, err := s.publicKeysReady(ctx)
	if err != nil {
		return PolicyStatus{}, err
	}
	return PolicyStatus{
		Enabled:                     policy.Enabled,
		RequireEnabledProvider:      policy.RequireEnabledProvider,
		UpdatedAt:                   policy.UpdatedAt,
		HasEnabledMicrosoftProvider: hasMicrosoft,
		PublicKeysReady:             keysReady,
	}, nil
}

func (s Service) hasEnabledMicrosoftProvider(ctx context.Context) (bool, error) {
	checker := s.ProviderStatus
	if checker == nil && s.DB != nil {
		checker = s.DB.Identities
	}
	if checker == nil {
		return false, nil
	}
	return checker.HasEnabledProviderByAdapter(ctx, identitysvc.AdapterMicrosoft)
}

func (s Service) publicKeysReady(ctx context.Context) (bool, error) {
	if s.Redis == nil {
		return false, nil
	}
	keys, err := s.Redis.GetOfficialPublicKeys(ctx)
	if errors.Is(err, redisstore.ErrCacheMiss) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return len(keys.ProfilePropertyKeys) > 0, nil
}

func (s Service) policyStore() PolicyStore {
	if s.PolicyStore != nil {
		return s.PolicyStore
	}
	if s.DB != nil {
		return s.DB.OfficialJoin
	}
	return nil
}

func (s Service) authLookup() JoinAuthorizationLookup {
	if s.AuthLookup != nil {
		return s.AuthLookup
	}
	if s.DB != nil {
		return s.DB.OfficialProfiles
	}
	return nil
}

func (s Service) actorResolver() UserActorResolver {
	if s.ActorResolver != nil {
		return s.ActorResolver
	}
	if s.DB != nil {
		return s.DB.Permissions
	}
	return nil
}

func permissionDenied() error {
	return util.HTTPError{Status: http.StatusForbidden, Object: "permission", Operation: "check", Reason: "denied"}
}
