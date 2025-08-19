package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gomailbox/gomailbox/internal/models"
	"github.com/gomailbox/gomailbox/internal/validation"
)

func createAliasHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.CreateAliasRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Validate source email
		if err := validation.ValidateEmail(req.Src); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid source email: " + err.Error()})
			return
		}

		// Validate destination email (Dst is a single email string in the model)
		if err := validation.ValidateEmail(req.Dst); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid destination email: " + err.Error()})
			return
		}

		// Validate domain
		if err := validation.ValidateDomain(req.Domain); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Get domain
		domain, err := deps.DomainRepo.GetByName(c.Request.Context(), req.Domain)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "domain not found"})
			return
		}

		alias := &models.Alias{
			DomainID: domain.ID,
			Src:      req.Src,
			Dst:      req.Dst,
			IsActive: true,
		}

		if err := deps.AliasRepo.Create(c.Request.Context(), alias); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, alias)
	}
}

func listAliasesHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		domainParam := c.Query("domain")
		limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
		offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

		if domainParam == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "domain parameter required"})
			return
		}

		// Validate domain
		if err := validation.ValidateDomain(domainParam); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Validate pagination
		page := (offset / limit) + 1
		if err := validation.ValidatePaginationParams(page, limit); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		domain, err := deps.DomainRepo.GetByName(c.Request.Context(), domainParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "domain not found"})
			return
		}

		aliases, err := deps.AliasRepo.ListByDomain(c.Request.Context(), domain.ID, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"aliases": aliases,
			"limit":   limit,
			"offset":  offset,
		})
	}
}

func getAliasHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid alias id"})
			return
		}

		alias, err := deps.AliasRepo.GetByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, alias)
	}
}

func updateAliasHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid alias id"})
			return
		}

		var req models.UpdateAliasRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		updates := make(map[string]interface{})
		if req.Dst != nil {
			updates["dst"] = *req.Dst
		}
		if req.IsActive != nil {
			updates["is_active"] = *req.IsActive
		}

		if err := deps.AliasRepo.Update(c.Request.Context(), id, updates); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "alias updated successfully"})
	}
}

func deleteAliasHandler(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid alias id"})
			return
		}

		if err := deps.AliasRepo.Delete(c.Request.Context(), id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "alias deleted successfully"})
	}
}