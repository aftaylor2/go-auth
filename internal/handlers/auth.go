package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/aftaylor2/go-auth/internal/auth"
	"github.com/aftaylor2/go-auth/internal/database"
	"github.com/aftaylor2/go-auth/internal/models"
)

type AuthHandler struct {
	userRepo   *database.UserRepository
	jwtManager *auth.JWTManager
}

func NewAuthHandler(userRepo *database.UserRepository, jwtManager *auth.JWTManager) *AuthHandler {
	return &AuthHandler{
		userRepo:   userRepo,
		jwtManager: jwtManager,
	}
}

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Username == "" || req.Email == "" || req.Password == "" {
		respondError(w, http.StatusBadRequest, "username, email, and password are required")
		return
	}

	if len(req.Password) < 8 {
		respondError(w, http.StatusBadRequest, "password must be at least 8 characters")
		return
	}

	passwordHash, err := auth.HashPassword(req.Password)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to process password")
		return
	}

	user := &models.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: passwordHash,
		Name:         req.Name,
		AccountType:  models.AccountTypeUser,
		Scopes:       models.DefaultUserScopes,
	}

	if err := h.userRepo.Create(user); err != nil {
		if errors.Is(err, database.ErrDuplicateUser) {
			respondError(w, http.StatusConflict, "username or email already exists")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	respondJSON(w, http.StatusCreated, user)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Username == "" || req.Password == "" {
		respondError(w, http.StatusBadRequest, "username and password are required")
		return
	}

	user, err := h.userRepo.GetByUsername(req.Username)
	if err != nil {
		if errors.Is(err, database.ErrUserNotFound) {
			respondError(w, http.StatusUnauthorized, "invalid credentials")
			return
		}
		respondError(w, http.StatusInternalServerError, "failed to authenticate")
		return
	}

	if !auth.CheckPassword(req.Password, user.PasswordHash) {
		respondError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	accessToken, expiresAt, err := h.jwtManager.GenerateAccessToken(
		user.ID, user.Username, string(user.AccountType), user.Scopes,
	)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	refreshToken, refreshExpiresAt, err := h.jwtManager.GenerateRefreshToken()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to generate refresh token")
		return
	}

	if err := h.userRepo.SaveRefreshToken(user.ID, refreshToken, refreshExpiresAt); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to save refresh token")
		return
	}

	respondJSON(w, http.StatusOK, TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(time.Until(expiresAt).Seconds()),
	})
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.RefreshToken == "" {
		respondError(w, http.StatusBadRequest, "refresh_token is required")
		return
	}

	storedToken, err := h.userRepo.GetRefreshToken(req.RefreshToken)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "invalid refresh token")
		return
	}

	if time.Now().After(storedToken.ExpiresAt) {
		h.userRepo.DeleteRefreshToken(req.RefreshToken)
		respondError(w, http.StatusUnauthorized, "refresh token expired")
		return
	}

	user, err := h.userRepo.GetByID(storedToken.UserID)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "user not found")
		return
	}

	if err := h.userRepo.DeleteRefreshToken(req.RefreshToken); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to invalidate old token")
		return
	}

	accessToken, expiresAt, err := h.jwtManager.GenerateAccessToken(
		user.ID, user.Username, string(user.AccountType), user.Scopes,
	)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to generate token")
		return
	}

	newRefreshToken, refreshExpiresAt, err := h.jwtManager.GenerateRefreshToken()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to generate refresh token")
		return
	}

	if err := h.userRepo.SaveRefreshToken(user.ID, newRefreshToken, refreshExpiresAt); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to save refresh token")
		return
	}

	respondJSON(w, http.StatusOK, TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int64(time.Until(expiresAt).Seconds()),
	})
}


