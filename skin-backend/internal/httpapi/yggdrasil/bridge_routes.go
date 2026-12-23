package yggdrasil

import (
	"net/http"

	"element-skin/backend/internal/httpapi/shared"
	fallbacksvc "element-skin/backend/internal/service/fallback"
	officialjoinsvc "element-skin/backend/internal/service/officialjoin"
	"element-skin/backend/internal/util"
)

func (h Handler) BridgeMetadata(w http.ResponseWriter, req *http.Request) {
	res, err := h.ygg.BridgeMetadata(req.Context(), shared.CurrentActor(req))
	if err != nil {
		util.Error(w, err)
		return
	}
	util.JSON(w, http.StatusOK, res)
}

func (h Handler) BridgePublicKeys(w http.ResponseWriter, req *http.Request) {
	res, err := h.ygg.BridgePublicKeys(req.Context(), shared.CurrentActor(req))
	if err != nil {
		util.Error(w, err)
		return
	}
	util.JSON(w, http.StatusOK, res)
}

func (h Handler) BridgeHasJoined(w http.ResponseWriter, req *http.Request) {
	username := req.URL.Query().Get("username")
	serverID := req.URL.Query().Get("serverId")
	ip := req.URL.Query().Get("ip")

	officialResp, err := h.officialJoin.HasJoined(req.Context(), username, serverID, ip)
	if err != nil {
		util.Error(w, err)
		return
	}
	switch officialResp.Outcome {
	case officialjoinsvc.OutcomeAllowed:
		writeRawJSON(w, officialResp.Status, officialResp.Body)
		return
	case officialjoinsvc.OutcomeDenied:
		w.WriteHeader(http.StatusNoContent)
		return
	}

	resp, err := h.fallback.HasJoined(req.Context(), username, serverID, ip)
	if err != nil {
		util.Error(w, err)
		return
	}
	if writeFallback(w, resp) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h Handler) BridgeProfile(w http.ResponseWriter, req *http.Request) {
	uuid := req.PathValue("uuid")
	unsigned := req.URL.Query().Get("unsigned") != "false"
	resp, err := h.fallback.GetProfile(req.Context(), uuid, unsigned)
	if err != nil {
		util.Error(w, err)
		return
	}
	if writeFallback(w, resp) {
		return
	}
	res, status, err := h.ygg.Profile(req.Context(), uuid, unsigned)
	if err != nil {
		util.Error(w, err)
		return
	}
	if status == http.StatusNoContent {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	util.JSON(w, http.StatusOK, res)
}

func (h Handler) BridgeLookupName(w http.ResponseWriter, req *http.Request) {
	playerName := req.PathValue("playerName")
	api := lookupAPI(req)
	var (
		resp *fallbacksvc.FallbackResponse
		err  error
	)
	if api == fallbacksvc.ServicesAPI {
		resp, err = h.fallback.ServicesLookup(req.Context(), playerName)
	} else {
		resp, err = h.fallback.GetProfileByName(req.Context(), playerName)
	}
	if err != nil {
		util.Error(w, err)
		return
	}
	if writeFallback(w, resp) {
		return
	}
	res, status, err := h.ygg.LookupName(req.Context(), playerName)
	if err != nil {
		util.Error(w, err)
		return
	}
	if status == http.StatusNoContent {
		if api == fallbacksvc.ServicesAPI {
			util.Error(w, util.YggError{Status: http.StatusNotFound, Code: "NOT_FOUND", Message: "Profile not found."})
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	util.JSON(w, http.StatusOK, res)
}
