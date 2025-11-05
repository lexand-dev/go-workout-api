package api

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"regexp"

	"github.com/lexandev/femProject/internal/store"
	"github.com/lexandev/femProject/internal/utils"
)

type registerUserRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `password:"password"`
	Bio      string `json:"bio"`
}

type UserHandler struct {
	userStore store.UserStore // interface store
	logger    *log.Logger
}

// New UserHandler with the provided store and logger
func NewUserHandler(userStore store.UserStore, logger *log.Logger) *UserHandler {
	return &UserHandler{
		userStore: userStore,
		logger:    logger,
	}
}

func (h *UserHandler) validateRegisterRequest(req *registerUserRequest) error {
	if req.Username == "" {
		return utils.NewValidationError("username is required")
	}
	if len(req.Username) < 3 || len(req.Username) > 50 {
		return utils.NewValidationError("username must be between 3 and 50 characters")
	}
	if req.Email == "" {
		return utils.NewValidationError("email is required")
	}
	if req.Password == "" {
		return utils.NewValidationError("password is required")
	}
	if len(req.Password) < 8 {
		return utils.NewValidationError("password must be at least 8 characters long")
	}

	// Validate email format using regex
	emailRegex := `^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`
	matched, err := regexp.MatchString(emailRegex, req.Email)
	if err != nil {
		return utils.NewValidationError("error validating email format")
	}
	if !matched {
		return utils.NewValidationError("invalid email format")
	}

	return nil
}

// CreateUser handles POST /users
func (h *UserHandler) HandleRegisterUser(w http.ResponseWriter, r *http.Request) {
	var req registerUserRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		h.logger.Printf("Error decoding register request: %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid request payload"})
		return
	}

	// validate
	err = h.validateRegisterRequest(&req)
	if err != nil {
		h.logger.Printf("Validation error: %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": err.Error()})
		return
	}

	// Create user from request
	user := store.User{
		Username: req.Username,
		Email:    req.Email,
	}

	if req.Bio != "" {
		user.Bio = req.Bio
	}

	// how do deal with password field
	err = user.PasswordHash.Set(req.Password)
	if err != nil {
		h.logger.Printf("Error setting password hash: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "failed to process password"})
		return
	}

	userCreated, err := h.userStore.CreateUser(&user)
	if err != nil {
		h.logger.Printf("Error creating user: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusCreated, utils.Envelope{"user": userCreated})
}

// GetUser handles GET /users/{id}
func (h *UserHandler) GetUserByUsername(w http.ResponseWriter, r *http.Request) {
	username, err := utils.ReadUsernameParam(r)
	if err != nil {
		h.logger.Printf("ERROR: readIDParam %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid workout id"})
	}

	user, err := h.userStore.GetUserByUsername(username)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "User not found", http.StatusNotFound)
			return
		}
		h.logger.Printf("Error getting user: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

// UpdateUser handles PUT /users/{id}
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	userId, err := utils.ReadIDParam(r)
	if err != nil {
		h.logger.Printf("ERROR: readIDParam %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid id"})
		return
	}

	var req registerUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Printf("Error decoding update request: %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": "invalid request payload"})
		return
	}

	// Validate the request
	err = h.validateRegisterRequest(&req)
	if err != nil {
		h.logger.Printf("Validation error: %v", err)
		utils.WriteJSON(w, http.StatusBadRequest, utils.Envelope{"error": err.Error()})
		return
	}

	// Create user from request
	user := store.User{
		Username: req.Username,
		Email:    req.Email,
		Bio:      req.Bio,
	}

	// Handle password if provided
	if req.Password != "" {
		err = user.PasswordHash.Set(req.Password)
		if err != nil {
			h.logger.Printf("Error setting password hash: %v", err)
			utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "failed to process password"})
			return
		}
	}

	user.ID = int(userId)

	err = h.userStore.UpdateUser(&user)
	if err != nil {
		if err == sql.ErrNoRows {
			utils.WriteJSON(w, http.StatusNotFound, utils.Envelope{"error": "user not found"})
			return
		}
		h.logger.Printf("Error updating user: %v", err)
		utils.WriteJSON(w, http.StatusInternalServerError, utils.Envelope{"error": "internal server error"})
		return
	}

	utils.WriteJSON(w, http.StatusOK, utils.Envelope{"user": "user updated"})
}
