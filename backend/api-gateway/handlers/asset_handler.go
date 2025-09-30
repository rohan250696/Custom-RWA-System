package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rohanranjan/custom-rwa-system/api-gateway/middleware"
	"github.com/rohanranjan/custom-rwa-system/core"
)

// AssetHandler handles asset-related requests
type AssetHandler struct {
	assetManager *core.AssetManager
}

// NewAssetHandler creates a new asset handler
func NewAssetHandler(assetManager *core.AssetManager) *AssetHandler {
	return &AssetHandler{
		assetManager: assetManager,
	}
}

// CreateAsset handles asset creation requests
func (h *AssetHandler) CreateAsset(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req core.CreateAssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set owner ID from authenticated user
	req.OwnerID = userID

	asset, err := h.assetManager.CreateAsset(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, asset)
}

// GetAsset retrieves an asset by ID
func (h *AssetHandler) GetAsset(c *gin.Context) {
	assetID := c.Param("id")

	asset, err := h.assetManager.GetAsset(assetID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Asset not found"})
		return
	}

	c.JSON(http.StatusOK, asset)
}

// ListUserAssets lists all assets for the authenticated user
func (h *AssetHandler) ListUserAssets(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	assets, err := h.assetManager.ListUserAssets(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list assets"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"assets": assets})
}

// ApproveAssetRequest represents an asset approval request
type ApproveAssetRequest struct {
	AssetID string `json:"asset_id" binding:"required"`
}

// ApproveAsset approves an asset for tokenization (admin only)
func (h *AssetHandler) ApproveAsset(c *gin.Context) {
	var req ApproveAssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.assetManager.ApproveAsset(req.AssetID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Asset approved successfully"})
}

// RejectAssetRequest represents an asset rejection request
type RejectAssetRequest struct {
	AssetID string `json:"asset_id" binding:"required"`
	Reason  string `json:"reason"`
}

// RejectAsset rejects an asset (admin only)
func (h *AssetHandler) RejectAsset(c *gin.Context) {
	var req RejectAssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.assetManager.RejectAsset(req.AssetID, req.Reason); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Asset rejected"})
}
