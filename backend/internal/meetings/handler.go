package meetings

import (
	"encoding/json"
	"net/http"

	"github.com/callerz/callerz/internal/auth"
	"github.com/callerz/callerz/internal/httputil"
	"github.com/callerz/callerz/internal/media"
	"github.com/callerz/callerz/internal/models"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	svc   *Service
	media *media.Service
}

func NewHandler(svc *Service, mediaSvc *media.Service) *Handler {
	return &Handler{svc: svc, media: mediaSvc}
}

type createRoomReq struct {
	Name     string `json:"name"`
	IsPublic bool   `json:"is_public"`
}

type inviteReq struct {
	ExpiresHours *int `json:"expires_hours"`
	MaxUses      *int `json:"max_uses"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	var req createRoomReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Name == "" {
		httputil.Error(w, http.StatusBadRequest, "name required")
		return
	}

	room, err := h.svc.CreateRoom(r.Context(), claims.UserID, req.Name, req.IsPublic)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "failed to create room")
		return
	}
	httputil.JSON(w, http.StatusCreated, room)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	rooms, err := h.svc.ListRooms(r.Context(), claims.UserID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "failed to list rooms")
		return
	}
	if rooms == nil {
		rooms = []models.Room{}
	}
	httputil.JSON(w, http.StatusOK, map[string]interface{}{"rooms": rooms})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	room, err := h.svc.GetRoomBySlug(r.Context(), slug)
	if err == ErrRoomNotFound {
		httputil.Error(w, http.StatusNotFound, "room not found")
		return
	}
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "failed to get room")
		return
	}
	httputil.JSON(w, http.StatusOK, room)
}

func (h *Handler) Join(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	slug := chi.URLParam(r, "slug")

	room, err := h.svc.JoinRoom(r.Context(), slug, claims.UserID)
	if err == ErrRoomNotFound {
		httputil.Error(w, http.StatusNotFound, "room not found")
		return
	}
	if err == ErrRoomFull {
		httputil.Error(w, http.StatusForbidden, "room is full")
		return
	}
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "failed to join room")
		return
	}

	ice := h.media.ICEConfig()
	httputil.JSON(w, http.StatusOK, map[string]interface{}{
		"room":       room,
		"ice_config": ice,
	})
}

func (h *Handler) JoinInvite(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	var req struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Token == "" {
		httputil.Error(w, http.StatusBadRequest, "token required")
		return
	}

	room, err := h.svc.JoinByInvite(r.Context(), req.Token, claims.UserID)
	if err == ErrInvalidInvite {
		httputil.Error(w, http.StatusForbidden, "invalid or expired invite")
		return
	}
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "failed to join")
		return
	}
	httputil.JSON(w, http.StatusOK, map[string]interface{}{
		"room":       room,
		"ice_config": h.media.ICEConfig(),
	})
}

func (h *Handler) CreateInvite(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	slug := chi.URLParam(r, "slug")

	var req inviteReq
	_ = json.NewDecoder(r.Body).Decode(&req)

	token, err := h.svc.CreateInvite(r.Context(), slug, claims.UserID, req.ExpiresHours, req.MaxUses)
	if err == ErrNotMember {
		httputil.Error(w, http.StatusForbidden, "not a member")
		return
	}
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "failed to create invite")
		return
	}
	httputil.JSON(w, http.StatusCreated, map[string]string{
		"token": token,
		"url":   "/join/" + token,
	})
}

func (h *Handler) ICEConfig(w http.ResponseWriter, r *http.Request) {
	httputil.JSON(w, http.StatusOK, h.media.ICEConfig())
}
