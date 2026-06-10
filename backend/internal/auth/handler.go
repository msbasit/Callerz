package auth

import (
	"encoding/json"
	"net/http"

	"github.com/callerz/callerz/internal/httputil"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

type registerReq struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

type loginReq struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authResp struct {
	Token string      `json:"token"`
	User  interface{} `json:"user"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Email == "" || req.Password == "" || req.DisplayName == "" {
		httputil.Error(w, http.StatusBadRequest, "email, password, and display_name required")
		return
	}
	if len(req.Password) < 8 {
		httputil.Error(w, http.StatusBadRequest, "password must be at least 8 characters")
		return
	}

	user, token, err := h.svc.Register(r.Context(), req.Email, req.Password, req.DisplayName)
	if err == ErrEmailTaken {
		httputil.Error(w, http.StatusConflict, "email already registered")
		return
	}
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "registration failed")
		return
	}
	httputil.JSON(w, http.StatusCreated, authResp{Token: token, User: user})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, token, err := h.svc.Login(r.Context(), req.Email, req.Password)
	if err == ErrInvalidCredentials {
		httputil.Error(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if err != nil {
		httputil.Error(w, http.StatusInternalServerError, "login failed")
		return
	}
	httputil.JSON(w, http.StatusOK, authResp{Token: token, User: user})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	claims := ClaimsFromContext(r.Context())
	user, err := h.svc.GetUser(r.Context(), claims.UserID)
	if err != nil {
		httputil.Error(w, http.StatusNotFound, "user not found")
		return
	}
	httputil.JSON(w, http.StatusOK, user)
}
