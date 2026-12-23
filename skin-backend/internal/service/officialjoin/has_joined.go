package officialjoin

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	permissiondb "element-skin/backend/internal/database/permission"
	"element-skin/backend/internal/permission"
	identitysvc "element-skin/backend/internal/service/identity"
	"element-skin/backend/internal/util"
)

const maxServerIDLength = 128

type HasJoinedOutcome int

const (
	OutcomeNotApplicable HasJoinedOutcome = iota
	OutcomeAllowed
	OutcomeDenied
)

type HasJoinedResult struct {
	Outcome HasJoinedOutcome
	Status  int
	Body    []byte
}

type mojangHasJoinedPayload struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (s Service) HasJoined(ctx context.Context, username, serverID, ip string) (HasJoinedResult, error) {
	store := s.policyStore()
	if store == nil {
		return HasJoinedResult{Outcome: OutcomeNotApplicable}, nil
	}
	policy, err := store.Get(ctx)
	if err != nil {
		return HasJoinedResult{}, err
	}
	if !policy.Enabled {
		return HasJoinedResult{Outcome: OutcomeNotApplicable}, nil
	}

	username = strings.TrimSpace(username)
	serverID = strings.TrimSpace(serverID)
	if !util.ValidProfileName(username) || serverID == "" || len(serverID) > maxServerIDLength {
		return HasJoinedResult{Outcome: OutcomeNotApplicable}, nil
	}

	status, body, err := s.fetchHasJoined(ctx, username, serverID, strings.TrimSpace(ip))
	if err != nil || status != http.StatusOK {
		return HasJoinedResult{Outcome: OutcomeNotApplicable}, nil
	}

	remoteUUID, ok := parseMojangProfileUUID(body)
	if !ok {
		return HasJoinedResult{Outcome: OutcomeDenied}, nil
	}

	lookup := s.authLookup()
	if lookup == nil {
		return HasJoinedResult{Outcome: OutcomeDenied}, nil
	}
	authz, err := lookup.GetJoinAuthorizationByRemoteUUID(ctx, remoteUUID)
	if err != nil {
		return HasJoinedResult{}, err
	}
	if authz == nil || authz.ProviderAdapter != identitysvc.AdapterMicrosoft {
		return HasJoinedResult{Outcome: OutcomeDenied}, nil
	}
	if policy.RequireEnabledProvider && !authz.ProviderEnabled {
		return HasJoinedResult{Outcome: OutcomeDenied}, nil
	}

	resolver := s.actorResolver()
	if resolver == nil {
		return HasJoinedResult{Outcome: OutcomeDenied}, nil
	}
	actor, err := resolver.ActorForUser(ctx, authz.UserID, permissiondb.EffectiveOptions{
		SessionKind:    permission.SessionKindYggdrasil,
		Entrypoint:     permission.EntrypointYggdrasil,
		ApplyBanPolicy: true,
	})
	if err != nil {
		return HasJoinedResult{}, err
	}
	if !actor.Has(yggJoinPermission) || !actor.Has(yggHasJoinedPermission) {
		return HasJoinedResult{Outcome: OutcomeDenied}, nil
	}

	return HasJoinedResult{
		Outcome: OutcomeAllowed,
		Status:  http.StatusOK,
		Body:    body,
	}, nil
}

func (s Service) fetchHasJoined(ctx context.Context, username, serverID, ip string) (int, []byte, error) {
	base := strings.TrimRight(s.sessionBaseURL(), "/")
	query := url.Values{
		"username": {username},
		"serverId": {serverID},
	}
	if ip != "" {
		query.Set("ip", ip)
	}
	return s.getBody(ctx, base+"/session/minecraft/hasJoined?"+query.Encode())
}

func parseMojangProfileUUID(body []byte) (string, bool) {
	var payload mojangHasJoinedPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return "", false
	}
	normalized := strings.ToLower(util.StripUUIDDashes(strings.TrimSpace(payload.ID)))
	if len(normalized) != 32 {
		return "", false
	}
	if _, err := hex.DecodeString(normalized); err != nil {
		return "", false
	}
	return normalized, true
}
