package api

import (
	"net/http"
	"regexp"
	"strings"

	"myv2ex/internal/auth"
	"myv2ex/internal/db/sqlc"

	"github.com/go-chi/chi/v5"
)

var usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_]{3,40}$`)

type authResponse struct {
	Token string `json:"token"`
	User  MeDTO  `json:"user"`
}

type registerRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	if !usernameRe.MatchString(req.Username) {
		writeError(w, http.StatusBadRequest, "username must be 3-40 letters, digits or underscores")
		return
	}
	if !strings.Contains(req.Email, "@") {
		writeError(w, http.StatusBadRequest, "a valid email is required")
		return
	}
	if len(req.Password) < 6 {
		writeError(w, http.StatusBadRequest, "password must be at least 6 characters")
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not hash password")
		return
	}

	user, err := s.q.CreateUser(r.Context(), sqlc.CreateUserParams{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: hash,
	})
	if err != nil {
		if isUniqueViolation(err) {
			writeError(w, http.StatusConflict, "username or email already taken")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not create user")
		return
	}

	s.respondWithToken(w, http.StatusCreated, user)
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	user, err := s.q.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		// Same message whether the email is unknown or the password is wrong,
		// so attackers can't tell which accounts exist.
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	if !auth.CheckPassword(req.Password, user.PasswordHash) {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	s.respondWithToken(w, http.StatusOK, user)
}

// respondWithToken issues a JWT and returns it alongside the user profile.
func (s *Server) respondWithToken(w http.ResponseWriter, status int, user sqlc.User) {
	token, err := s.tokens.Generate(user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create token")
		return
	}
	writeJSON(w, status, authResponse{Token: token, User: toMeDTO(user)})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	user, err := s.q.GetUserByID(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, toMeDTO(user))
}

type updateProfileRequest struct {
	Bio       string `json:"bio"`
	Website   string `json:"website"`
	AvatarURL string `json:"avatar_url"`
}

func (s *Server) handleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID, _ := userIDFromContext(r.Context())
	var req updateProfileRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	user, err := s.q.UpdateUserProfile(r.Context(), sqlc.UpdateUserProfileParams{
		ID:        userID,
		Bio:       req.Bio,
		Website:   req.Website,
		AvatarUrl: req.AvatarURL,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not update profile")
		return
	}
	writeJSON(w, http.StatusOK, toMeDTO(user))
}

func (s *Server) handleGetUser(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")
	user, err := s.q.GetUserByUsername(r.Context(), username)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, toUserDTO(user))
}

func (s *Server) handleListUserTopics(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")
	user, err := s.q.GetUserByUsername(r.Context(), username)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	limit, offset, page := paginationParams(r)
	rows, err := s.q.ListTopicsByAuthor(r.Context(), sqlc.ListTopicsByAuthorParams{
		AuthorID: user.ID,
		Limit:    limit,
		Offset:   offset,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load topics")
		return
	}
	writeJSON(w, http.StatusOK, ListResponse[TopicListItem]{
		Items: toTopicItemsByAuthor(rows), Page: page, Limit: limit,
	})
}
