package api

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func searchMessagesHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.Query("user")
		if user == "" {
			user = c.GetString("user_email")
		}
		
		query := c.Query("q")
		if query == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "query parameter required"})
			return
		}

		// Parse query string into doveadm search syntax
		searchQuery := parseSearchQuery(query)
		
		// Execute search to get UIDs
		searchResp, err := deps.DoveadmClient.Search(c.Request.Context(), user, searchQuery)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Extract UIDs from search results
		var uids []string
		if len(searchResp.Results) > 0 && len(searchResp.Results[0]) > 0 {
			for _, result := range searchResp.Results[0] {
				if uid, ok := result["uid"].(string); ok {
					uids = append(uids, uid)
				}
			}
		}

		if len(uids) == 0 {
			c.JSON(http.StatusOK, gin.H{
				"messages": []interface{}{},
				"total":    0,
			})
			return
		}

		// Fetch message metadata
		fields := []string{"uid", "flags", "hdr.from", "hdr.to", "hdr.subject", "date.received", "size.physical", "body.snippet"}
		search := []string{"uid", strings.Join(uids, ",")}
		
		fetchResp, err := deps.DoveadmClient.Fetch(c.Request.Context(), user, fields, search)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Format response
		var messages []map[string]interface{}
		if len(fetchResp.Results) > 0 {
			for _, results := range fetchResp.Results {
				for _, msg := range results {
					messages = append(messages, msg)
				}
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"messages": messages,
			"total":    len(messages),
		})
	}
}

func getMessageHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		uid := c.Param("uid")
		user := c.Query("user")
		if user == "" {
			user = c.GetString("user_email")
		}

		// Fetch full message
		fields := []string{"uid", "flags", "hdr", "body", "date.received", "size.physical"}
		search := []string{"uid", uid}
		
		fetchResp, err := deps.DoveadmClient.Fetch(c.Request.Context(), user, fields, search)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if len(fetchResp.Results) == 0 || len(fetchResp.Results[0]) == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "message not found"})
			return
		}

		c.JSON(http.StatusOK, fetchResp.Results[0][0])
	}
}

func getRawMessageHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		uid := c.Param("uid")
		user := c.Query("user")
		if user == "" {
			user = c.GetString("user_email")
		}

		// Fetch raw RFC5322 message using doveadm fetch
		fields := []string{"text"}
		search := []string{"uid", uid}
		
		fetchResp, err := deps.DoveadmClient.Fetch(c.Request.Context(), user, fields, search)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if len(fetchResp.Results) == 0 || len(fetchResp.Results[0]) == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "message not found"})
			return
		}

		result := fetchResp.Results[0][0]
		rawText, ok := result["text"].(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve raw message text"})
			return
		}

		// Return raw RFC5322 message with proper content type
		c.Header("Content-Type", "message/rfc822")
		c.Header("Content-Disposition", "inline; filename=\"message-"+uid+".eml\"")
		c.String(http.StatusOK, rawText)
	}
}

func getQuotaHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := c.Param("user")
		
		quotaResp, err := deps.DoveadmClient.QuotaGet(c.Request.Context(), user)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Extract quota information
		var quotaInfo map[string]interface{}
		if len(quotaResp.Results) > 0 && len(quotaResp.Results[0]) > 0 {
			quotaInfo = quotaResp.Results[0][0]
		}

		c.JSON(http.StatusOK, quotaInfo)
	}
}

func recalcQuotaHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			User string `json:"user" binding:"required,email"`
		}
		
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := deps.DoveadmClient.QuotaRecalc(c.Request.Context(), req.User); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"ok": true})
	}
}

// parseSearchQuery converts a simple query string to doveadm search syntax
func parseSearchQuery(query string) []string {
	// Simple implementation - enhance as needed
	parts := strings.Fields(query)
	var searchQuery []string
	
	for _, part := range parts {
		if strings.Contains(part, "from:") {
			searchQuery = append(searchQuery, "HEADER", "From", strings.TrimPrefix(part, "from:"))
		} else if strings.Contains(part, "to:") {
			searchQuery = append(searchQuery, "HEADER", "To", strings.TrimPrefix(part, "to:"))
		} else if strings.Contains(part, "subject:") {
			searchQuery = append(searchQuery, "HEADER", "Subject", strings.TrimPrefix(part, "subject:"))
		} else if strings.Contains(part, "since:") {
			searchQuery = append(searchQuery, "SINCE", strings.TrimPrefix(part, "since:"))
		} else if strings.Contains(part, "before:") {
			searchQuery = append(searchQuery, "BEFORE", strings.TrimPrefix(part, "before:"))
		} else {
			// Default to text search
			searchQuery = append(searchQuery, "TEXT", part)
		}
	}
	
	if len(searchQuery) == 0 {
		searchQuery = []string{"ALL"}
	}
	
	return searchQuery
}