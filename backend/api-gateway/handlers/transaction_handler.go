package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rohanranjan/custom-rwa-system/api-gateway/middleware"
	"github.com/rohanranjan/custom-rwa-system/core"
)

// TransactionHandler handles transaction-related requests
type TransactionHandler struct {
	orchestrator *core.TransactionOrchestrator
}

// NewTransactionHandler creates a new transaction handler
func NewTransactionHandler(orchestrator *core.TransactionOrchestrator) *TransactionHandler {
	return &TransactionHandler{
		orchestrator: orchestrator,
	}
}

// TokenizeAsset handles asset tokenization requests
func (h *TransactionHandler) TokenizeAsset(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req core.TokenizeAssetRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set user ID from authenticated user
	req.UserID = userID

	response, err := h.orchestrator.TokenizeAsset(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// TransferToken handles token transfer requests
func (h *TransactionHandler) TransferToken(c *gin.Context) {
	userID, exists := middleware.GetUserID(c)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var req core.TransferTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Set user ID from authenticated user
	req.UserID = userID

	response, err := h.orchestrator.TransferToken(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

// GetBalanceRequest represents a balance query request
type GetBalanceRequest struct {
	Chain        string `form:"chain" binding:"required"`
	TokenAddress string `form:"token_address" binding:"required"`
	Address      string `form:"address" binding:"required"`
}

// GetBalance retrieves token balance for an address
func (h *TransactionHandler) GetBalance(c *gin.Context) {
	var req GetBalanceRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	balance, err := h.orchestrator.GetBalance(req.Chain, req.TokenAddress, req.Address)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"chain":         req.Chain,
		"token_address": req.TokenAddress,
		"address":       req.Address,
		"balance":       balance,
	})
}
