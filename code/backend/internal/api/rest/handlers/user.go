package handlers

import (
	"digital-innovation/gostrategy/internal/api/core"
	"digital-innovation/gostrategy/internal/db"
	"digital-innovation/gostrategy/internal/logging"
	"digital-innovation/gostrategy/internal/models"
	"digital-innovation/gostrategy/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetCurrentUserHandler returns the currently logged-in user
// @Summary Get current user
// @Description Retrieve information about the currently logged-in user
// @Tags users
// @Produce json
// @Success 200 {object} models.UserDTO
// @Failure 401 {object} map[string]string "Unauthorized"
// @Router /users/me [get]
func (h *Handler) GetCurrentUserHandler(c *gin.Context) {
	user := core.EnsureAuthenticated(c)
	if user == nil {
		return
	}

	fullUser, err := db.GetUserByID(c.Request.Context(), user.ID)
	if err != nil {
		core.SendError(c, "User not found", http.StatusNotFound)
		return
	}

	core.SendJSON(c, fullUser.DTO(), http.StatusOK)
}

// GetUserHandler retrieves user information by ID
// @Summary Get user by ID
// @Description Retrieve information about a user by their ID
// @Tags users
// @Produce json
// @Param id path int true "User ID"
// @Success 200 {object} models.UserDTO
// @Failure 400 {object} map[string]string "Invalid or missing user ID"
// @Failure 404 {object} map[string]string "User not found"
// @Router /users/{id} [get]
func (h *Handler) GetUserHandler(c *gin.Context) {
	userID, err := core.ParseID(c, "id")
	if err != nil || userID == 0 {
		core.SendError(c, "Invalid or missing user ID", http.StatusBadRequest)
		return
	}

	user, err := db.GetUserByID(c.Request.Context(), userID)
	if err != nil {
		core.SendError(c, "User not found", http.StatusNotFound)
		return
	}

	core.SendJSON(c, user.DTO(), http.StatusOK)
}

// GetUserByNameHandler retrieves user information by username, ignoring case
// @Summary Get user by username
// @Description Retrieve public information about a user by their username (case-insensitive)
// @Tags users
// @Produce json
// @Param username path string true "Username"
// @Success 200 {object} models.UserDTO
// @Failure 404 {object} map[string]string "User not found"
// @Router /users/by-name/{username} [get]
func (h *Handler) GetUserByNameHandler(c *gin.Context) {
	user, err := db.GetUserByUsername(c.Request.Context(), c.Param("username"))
	if err != nil {
		core.SendError(c, "User not found", http.StatusNotFound)
		return
	}

	core.SendJSON(c, user.DTO(), http.StatusOK)
}

// ChangePasswordHandler handles password updates for the current user
// @Summary Change password
// @Description Update the password for the currently logged-in user
// @Tags users
// @Accept json
// @Produce json
// @Param request body models.ChangePasswordRequest true "Password update details"
// @Success 200 {object} map[string]string "Password updated successfully"
// @Failure 400 {object} map[string]string "Invalid request body or passwords don't match"
// @Failure 401 {object} map[string]string "Unauthorized or invalid current password"
// @Failure 500 {object} map[string]string "Failed to update password"
// @Router /users/me/password [post]
func (h *Handler) ChangePasswordHandler(c *gin.Context) {
	user := core.EnsureAuthenticated(c)
	if user == nil {
		return
	}

	var req models.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		core.SendError(c, "Invalid request body", http.StatusBadRequest)
		return
	}

	if err := utils.ValidatePassword(req.OldPassword); err != nil {
		core.SendError(c, "Current password: "+err.Error(), http.StatusBadRequest)
		return
	}
	if err := utils.ValidatePassword(req.NewPassword); err != nil {
		core.SendError(c, "New password: "+err.Error(), http.StatusBadRequest)
		return
	}

	if err := utils.ValidatePassword(req.ConfirmPassword); err != nil {
		core.SendError(c, "Confirm password: "+err.Error(), http.StatusBadRequest)
		return
	}

	if req.NewPassword != req.ConfirmPassword {
		core.SendError(c, "New passwords do not match", http.StatusBadRequest)
		return
	}

	// Verify current password
	_, err := db.AuthenticateUser(c.Request.Context(), user.Username, req.OldPassword)
	if err != nil {
		logging.Debug(logging.TagWeb, "Password change failed for user %s: %v", user.Username, err)
		core.SendError(c, "Invalid current password", http.StatusUnauthorized)
		return
	}

	if err := utils.ValidateNewPassword(req.NewPassword); err != nil {
		core.SendError(c, err.Error(), http.StatusBadRequest)
		return
	}

	// Update password
	if err := db.UpdateUserPassword(c.Request.Context(), user.ID, req.NewPassword); err != nil {
		logging.Debug(logging.TagWeb, "Failed to update password for user %d: %v", user.ID, err)
		core.SendError(c, "Failed to update password", http.StatusInternalServerError)
		return
	}

	logging.Debug(logging.TagWeb, "Password updated successfully for user %d", user.ID)
	core.SendJSON(c, models.MessageResponse{Message: "Password updated successfully"}, http.StatusOK)
}
