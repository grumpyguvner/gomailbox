package api

import (
	"fmt"
	"net/http"
	"net/smtp"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gomailbox/gomailbox/internal/mail"
	"github.com/gomailbox/gomailbox/internal/models"
	"github.com/gomailbox/gomailbox/internal/sse"
	"github.com/gomailbox/gomailbox/internal/validation"
)

func sendMessageHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.SendMessageRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Validate sender email
		if err := validation.ValidateEmail(req.From); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid sender email: " + err.Error()})
			return
		}

		// Validate sender is authenticated user
		userEmail := c.GetString("user_email")
		if req.From != userEmail {
			c.JSON(http.StatusForbidden, gin.H{"error": "can only send from authenticated user's email"})
			return
		}

		// Validate recipient emails
		if len(req.To) > 0 {
			if err := validation.ValidateEmailList(req.To); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid To recipients: " + err.Error()})
				return
			}
		}
		if len(req.Cc) > 0 {
			if err := validation.ValidateEmailList(req.Cc); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid Cc recipients: " + err.Error()})
				return
			}
		}
		if len(req.Bcc) > 0 {
			if err := validation.ValidateEmailList(req.Bcc); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid Bcc recipients: " + err.Error()})
				return
			}
		}

		// Validate subject
		if err := validation.ValidateSubject(req.Subject); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Check recipient count
		totalRecipients := len(req.To) + len(req.Cc) + len(req.Bcc)
		if totalRecipients > deps.Config.Mail.MaxRecipients {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": fmt.Sprintf("too many recipients (max: %d)", deps.Config.Mail.MaxRecipients),
			})
			return
		}

		// Check attachment sizes
		totalAttachmentSize := int64(0)
		for _, attachment := range req.Attachments {
			// Base64 content is 4/3 the size of binary
			size := int64(len(attachment.ContentBase64) * 3 / 4)
			if err := validation.ValidateAttachmentSize(size); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "attachment " + attachment.Filename + ": " + err.Error()})
				return
			}
			totalAttachmentSize += size
		}

		// Check total message size estimate
		messageSizeEstimate := int64(len(req.Subject) + len(req.Text) + len(req.HTML)) + totalAttachmentSize
		if err := validation.ValidateMessageSize(messageSizeEstimate); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Build RFC5322 message
		builder := mail.NewMessageBuilder(&req)
		message, messageID, err := builder.Build()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to build message"})
			return
		}

		// Generate queue ID
		queueID := uuid.New().String()

		// Save to Sent folder via doveadm
		err = deps.DoveadmClient.SaveMessage(c.Request.Context(), req.From, "Sent", message, []string{"\\Seen"})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save to Sent folder"})
			return
		}

		// Create delivery status record
		deliveryStatus := &models.DeliveryStatus{
			QueueID:      queueID,
			MessageID:    messageID,
			UserEmail:    req.From,
			Status:       "queued",
			AttemptCount: 0,
		}
		if err := deps.DeliveryRepo.Create(c.Request.Context(), deliveryStatus); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create delivery status"})
			return
		}

		// Send SSE event for mail sent (immediate event)
		if deps.SSEHub != nil {
			userIDRaw, _ := c.Get("userID")
			if userID, ok := userIDRaw.(int); ok {
				deps.SSEHub.Broadcast(sse.Event{
					Type:      sse.EventMailSent,
					UserID:    userID,
					Timestamp: time.Now(),
					Data: map[string]interface{}{
						"queue_id":   queueID,
						"message_id": messageID,
						"subject":    req.Subject,
						"to":         req.To,
						"cc":         req.Cc,
						"status":     "queued",
					},
				})
			}
		}

		// Submit to Dovecot Submission asynchronously
		go func() {
			ctx := c.Request.Context()
			userID := c.GetInt("userID")
			err := submitMessage(deps, req.From, req.To, req.Cc, req.Bcc, message)
			
			if err != nil {
				errorStr := err.Error()
				deps.DeliveryRepo.UpdateStatus(ctx, queueID, "failed", 1, &errorStr)
				// Trigger webhook for failed delivery
				if deps.WebhookService != nil {
					updatedStatus, _ := deps.DeliveryRepo.GetByQueueID(ctx, queueID)
					if updatedStatus != nil {
						deps.WebhookService.TriggerDeliveryStatusWebhook(ctx, updatedStatus)
					}
				}
				// Send SSE event for failed delivery
				if deps.SSEHub != nil {
					deps.SSEHub.Broadcast(sse.Event{
						Type:      sse.EventDeliveryStatus,
						UserID:    userID,
						Timestamp: time.Now(),
						Data: map[string]interface{}{
							"queue_id":   queueID,
							"message_id": messageID,
							"status":     "failed",
							"error":      err.Error(),
						},
					})
				}
			} else {
				deps.DeliveryRepo.UpdateStatus(ctx, queueID, "delivered", 1, nil)
				// Trigger webhook for successful delivery
				if deps.WebhookService != nil {
					updatedStatus, _ := deps.DeliveryRepo.GetByQueueID(ctx, queueID)
					if updatedStatus != nil {
						deps.WebhookService.TriggerDeliveryStatusWebhook(ctx, updatedStatus)
					}
				}
				// Send SSE event for successful delivery
				if deps.SSEHub != nil {
					deps.SSEHub.Broadcast(sse.Event{
						Type:      sse.EventDeliveryStatus,
						UserID:    userID,
						Timestamp: time.Now(),
						Data: map[string]interface{}{
							"queue_id":   queueID,
							"message_id": messageID,
							"status":     "delivered",
							"recipients": append(append(req.To, req.Cc...), req.Bcc...),
						},
					})
				}
			}
		}()

		c.JSON(http.StatusAccepted, models.SendMessageResponse{
			QueueID:   queueID,
			Status:    "queued",
			MessageID: messageID,
		})
	}
}

func submitMessage(deps Dependencies, from string, to, cc, bcc []string, message string) error {
	// Connect to Dovecot Submission
	addr := fmt.Sprintf("%s:%d", deps.Config.Dovecot.SubmissionHost, deps.Config.Dovecot.SubmissionPort)
	
	// Get user credentials for authentication
	// In production, this should use the authenticated user's credentials or a service account
	auth := smtp.PlainAuth("", from, "password", deps.Config.Dovecot.SubmissionHost)
	
	// Combine all recipients
	recipients := append(append(to, cc...), bcc...)
	
	// Send the message
	err := smtp.SendMail(addr, auth, from, recipients, []byte(message))
	return err
}

func getDeliveryStatusHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		queueID := c.Param("queue_id")
		
		status, err := deps.DeliveryRepo.GetByQueueID(c.Request.Context(), queueID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "delivery status not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"queue_id":      status.QueueID,
			"status":        status.Status,
			"message_id":    status.MessageID,
			"attempts":      status.AttemptCount,
			"last_error":    status.LastError,
			"last_updated":  status.UpdatedAt,
		})
	}
}