package api

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gomailbox/gomailbox/internal/models"
	"github.com/gomailbox/gomailbox/internal/validation"
)

func createUserHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.CreateUserRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Validate username
		if err := validation.ValidateUsername(req.Username); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Validate domain
		if err := validation.ValidateDomain(req.Domain); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Validate password
		if err := validation.ValidatePassword(req.Password); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Validate quota if provided
		if req.QuotaBytes > 0 {
			if err := validation.ValidateQuota(req.QuotaBytes); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}
		}

		// Get domain
		domain, err := deps.DomainRepo.GetByName(c.Request.Context(), req.Domain)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "domain not found"})
			return
		}

		// Hash password
		passwordHash, err := deps.AuthService.HashPassword(req.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
			return
		}

		// Set default quota if not provided
		if req.QuotaBytes == 0 {
			req.QuotaBytes = deps.Config.Mail.DefaultQuota
		}

		user := &models.User{
			DomainID:     domain.ID,
			Username:     req.Username,
			PasswordHash: passwordHash,
			QuotaBytes:   req.QuotaBytes,
			IsActive:     true,
		}

		if err := deps.UserRepo.Create(c.Request.Context(), user); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Create special-use mailboxes
		go func() {
			ctx := c.Request.Context()
			mailboxes := []string{"Sent", "Drafts", "Trash", "Junk"}
			for _, mbox := range mailboxes {
				deps.DoveadmClient.CreateMailbox(ctx, user.Email, mbox)
			}
		}()

		c.JSON(http.StatusCreated, user)
	}
}

func listUsersHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		domainParam := c.Query("domain")
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
		offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

		if domainParam == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "domain parameter required"})
			return
		}

		domain, err := deps.DomainRepo.GetByName(c.Request.Context(), domainParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "domain not found"})
			return
		}

		users, err := deps.UserRepo.ListByDomain(c.Request.Context(), domain.ID, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"users":  users,
			"limit":  limit,
			"offset": offset,
		})
	}
}

func getUserHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
			return
		}

		user, err := deps.UserRepo.GetByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, user)
	}
}

func updateUserHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
			return
		}

		var req models.UpdateUserRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		updates := make(map[string]interface{})

		if req.Password != nil {
			passwordHash, err := deps.AuthService.HashPassword(*req.Password)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash password"})
				return
			}
			updates["password_hash"] = passwordHash
		}

		if req.QuotaBytes != nil {
			updates["quota_bytes"] = *req.QuotaBytes
		}

		if req.IsActive != nil {
			updates["is_active"] = *req.IsActive
		}

		if err := deps.UserRepo.Update(c.Request.Context(), id, updates); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "user updated successfully"})
	}
}

func deleteUserHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
			return
		}

		// Get user to find email for mailbox deletion
		user, err := deps.UserRepo.GetByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		// Delete from database
		if err := deps.UserRepo.Delete(c.Request.Context(), id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// TODO: Clean up mailboxes via doveadm
		go func() {
			// This would need a separate doveadm command to delete user's mail storage
			fmt.Printf("TODO: Clean up mailboxes for user %s\n", user.Email)
		}()

		c.JSON(http.StatusOK, gin.H{"message": "user deleted successfully"})
	}
}