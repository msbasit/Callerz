package storage

import (
	"net/http"

	"github.com/callerz/callerz/internal/auth"
	"github.com/callerz/callerz/internal/httputil"
	"github.com/callerz/callerz/internal/meetings"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	svc      *Service
	meetings *meetings.Service
}

func NewHandler(svc *Service, meetingSvc *meetings.Service) *Handler {
	return &Handler{svc: svc, meetings: meetingSvc}
}

func (h *Handler) Upload(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	slug := chi.URLParam(r, "slug")

	room, err := h.meetings.GetRoomBySlug(r.Context(), slug)
	if err != nil {
		httputil.Error(w, http.StatusNotFound, "room not found")
		return
	}
	member, _ := h.meetings.IsMember(r.Context(), room.ID, claims.UserID)
	if !member {
		httputil.Error(w, http.StatusForbidden, "not a member")
		return
	}

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid multipart form")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, "file required")
		return
	}
	defer file.Close()

	meta, err := h.svc.Save(r.Context(), room.ID, claims.UserID, header.Filename, file, header.Size)
	if err != nil {
		httputil.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	httputil.JSON(w, http.StatusCreated, meta)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	slug := chi.URLParam(r, "slug")

	room, err := h.meetings.GetRoomBySlug(r.Context(), slug)
	if err != nil {
		httputil.Error(w, http.StatusNotFound, "room not found")
		return
	}
	member, _ := h.meetings.IsMember(r.Context(), room.ID, claims.UserID)
	if !member {
		httputil.Error(w, http.StatusForbidden, "not a member")
		return
	}

	files, err := h.svc.List(r.Context(), room.ID)
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "failed to list files")
		return
	}
	httputil.JSON(w, http.StatusOK, map[string]interface{}{"files": files})
}

func (h *Handler) Download(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFromContext(r.Context())
	fileID := chi.URLParam(r, "id")

	meta, path, err := h.svc.Open(r.Context(), fileID)
	if err != nil {
		httputil.Error(w, http.StatusNotFound, "file not found")
		return
	}

	member, _ := h.meetings.IsMember(r.Context(), meta.RoomID, claims.UserID)
	if !member {
		httputil.Error(w, http.StatusForbidden, "not a member")
		return
	}

	w.Header().Set("Content-Type", meta.MimeType)
	w.Header().Set("Content-Disposition", "inline; filename=\""+meta.Filename+"\"")
	http.ServeFile(w, r, path)
}
