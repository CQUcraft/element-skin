package admin

import (
	"net/http"

	"element-skin/backend/internal/httpapi/shared"
	officialjoinsvc "element-skin/backend/internal/service/officialjoin"
	"element-skin/backend/internal/util"
)

func (h Handler) GetOfficialJoinPolicy(w http.ResponseWriter, req *http.Request) {
	status, err := h.officialJoin.ReadPolicy(req.Context(), shared.CurrentActor(req))
	if err != nil {
		util.Error(w, err)
		return
	}
	util.JSON(w, http.StatusOK, status)
}

func (h Handler) PutOfficialJoinPolicy(w http.ResponseWriter, req *http.Request) {
	var body officialjoinsvc.PolicyInput
	if err := shared.DecodeJSON(req, &body); err != nil {
		util.Error(w, util.HTTPError{Status: http.StatusBadRequest, Object: "request", Operation: "decode", Reason: "invalid"})
		return
	}
	status, err := h.officialJoin.UpdatePolicy(req.Context(), shared.CurrentActor(req), body)
	if err != nil {
		util.Error(w, err)
		return
	}
	util.JSON(w, http.StatusOK, status)
}

func (h Handler) RefreshOfficialJoinPublicKeys(w http.ResponseWriter, req *http.Request) {
	status, err := h.officialJoin.RefreshPublicKeysAsAdmin(req.Context(), shared.CurrentActor(req))
	if err != nil {
		util.Error(w, err)
		return
	}
	util.JSON(w, http.StatusOK, status)
}
