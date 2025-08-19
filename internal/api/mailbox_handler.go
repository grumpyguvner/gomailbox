package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gomailbox/gomailbox/internal/validation"
)

type CreateMailboxRequest struct {
	User       string  `json:"user" binding:"required,email"`
	Name       string  `json:"name" binding:"required"`
	SpecialUse *string `json:"special_use,omitempty"`
}

type DeleteMailboxRequest struct {
	User string `json:"user" binding:"required,email"`
	Name string `json:"name" binding:"required"`
}

func createMailboxHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateMailboxRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Validate mailbox name
		if err := validation.ValidateMailboxName(req.Name); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Verify user has permission (for now, allow if authenticated)
		userEmail := c.GetString("user_email")
		if req.User != userEmail {
			c.JSON(http.StatusForbidden, gin.H{"error": "can only create mailboxes for authenticated user"})
			return
		}

		if err := deps.DoveadmClient.CreateMailbox(c.Request.Context(), req.User, req.Name); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

func listMailboxesHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.Query("user")
		if user == "" {
			user = c.GetString("user_email")
		}

		// Validate email if provided
		if user != "" {
			if err := validation.ValidateEmail(user); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user email: " + err.Error()})
				return
			}
		}

		// For now, return a static list
		// In production, use doveadm mailbox list
		mailboxes := []map[string]interface{}{
			{"name": "INBOX", "special_use": "\\Inbox"},
			{"name": "Sent", "special_use": "\\Sent"},
			{"name": "Drafts", "special_use": "\\Drafts"},
			{"name": "Trash", "special_use": "\\Trash"},
			{"name": "Junk", "special_use": "\\Junk"},
		}

		c.JSON(http.StatusOK, gin.H{
			"mailboxes": mailboxes,
			"user":      user,
		})
	}
}

func deleteMailboxHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req DeleteMailboxRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Verify user has permission
		userEmail := c.GetString("user_email")
		if req.User != userEmail {
			c.JSON(http.StatusForbidden, gin.H{"error": "can only delete mailboxes for authenticated user"})
			return
		}

		// Prevent deletion of special-use mailboxes
		specialMailboxes := []string{"INBOX", "Sent", "Drafts", "Trash", "Junk"}
		for _, special := range specialMailboxes {
			if req.Name == special {
				c.JSON(http.StatusBadRequest, gin.H{"error": "cannot delete special-use mailbox"})
				return
			}
		}

		// TODO: Implement mailbox deletion via doveadm
		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}