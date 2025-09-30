package core

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rohanranjan/custom-rwa-system/models"
)

// AssetManager handles RWA asset lifecycle management
type AssetManager struct {
	db DatabaseInterface
}

// DatabaseInterface defines database operations
type DatabaseInterface interface {
	CreateAsset(asset *models.Asset) error
	GetAsset(id string) (*models.Asset, error)
	UpdateAsset(asset *models.Asset) error
	ListAssetsByOwner(ownerID string) ([]*models.Asset, error)
	CreateTokenizedAsset(tokenizedAsset *models.TokenizedAsset) error
	GetTokenizedAssetByAssetID(assetID string) (*models.TokenizedAsset, error)
}

// NewAssetManager creates a new asset manager
func NewAssetManager(db DatabaseInterface) *AssetManager {
	return &AssetManager{
		db: db,
	}
}

// CreateAsset creates a new RWA asset request
func (am *AssetManager) CreateAsset(req *CreateAssetRequest) (*models.Asset, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid asset request: %w", err)
	}

	asset := &models.Asset{
		ID:            uuid.New().String(),
		OwnerID:       req.OwnerID,
		Name:          req.Name,
		Description:   req.Description,
		AssetType:     req.AssetType,
		Valuation:     req.Valuation,
		Currency:      req.Currency,
		Status:        "pending",
		DocumentsHash: req.DocumentsHash,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := am.db.CreateAsset(asset); err != nil {
		return nil, fmt.Errorf("failed to create asset: %w", err)
	}

	return asset, nil
}

// ApproveAsset approves an asset for tokenization
func (am *AssetManager) ApproveAsset(assetID string) error {
	asset, err := am.db.GetAsset(assetID)
	if err != nil {
		return fmt.Errorf("failed to get asset: %w", err)
	}

	if asset.Status != "pending" {
		return errors.New("only pending assets can be approved")
	}

	asset.Status = "approved"
	asset.UpdatedAt = time.Now()

	if err := am.db.UpdateAsset(asset); err != nil {
		return fmt.Errorf("failed to update asset: %w", err)
	}

	return nil
}

// RejectAsset rejects an asset request
func (am *AssetManager) RejectAsset(assetID string, reason string) error {
	asset, err := am.db.GetAsset(assetID)
	if err != nil {
		return fmt.Errorf("failed to get asset: %w", err)
	}

	asset.Status = "rejected"
	asset.UpdatedAt = time.Now()

	if err := am.db.UpdateAsset(asset); err != nil {
		return fmt.Errorf("failed to update asset: %w", err)
	}

	return nil
}

// MarkAssetTokenized marks an asset as tokenized
func (am *AssetManager) MarkAssetTokenized(assetID, chain, tokenAddress string, totalSupply int64, decimals int) error {
	asset, err := am.db.GetAsset(assetID)
	if err != nil {
		return fmt.Errorf("failed to get asset: %w", err)
	}

	if asset.Status != "approved" {
		return errors.New("only approved assets can be tokenized")
	}

	// Create tokenized asset record
	tokenizedAsset := &models.TokenizedAsset{
		ID:            uuid.New().String(),
		AssetID:       assetID,
		Chain:         chain,
		TokenAddress:  tokenAddress,
		TokenStandard: getTokenStandard(chain),
		TotalSupply:   totalSupply,
		Decimals:      decimals,
		DeployedAt:    time.Now(),
		CreatedAt:     time.Now(),
	}

	if err := am.db.CreateTokenizedAsset(tokenizedAsset); err != nil {
		return fmt.Errorf("failed to create tokenized asset: %w", err)
	}

	// Update asset status
	asset.Status = "tokenized"
	asset.UpdatedAt = time.Now()

	if err := am.db.UpdateAsset(asset); err != nil {
		return fmt.Errorf("failed to update asset: %w", err)
	}

	return nil
}

// GetAsset retrieves an asset by ID
func (am *AssetManager) GetAsset(assetID string) (*models.Asset, error) {
	return am.db.GetAsset(assetID)
}

// ListUserAssets lists all assets for a user
func (am *AssetManager) ListUserAssets(userID string) ([]*models.Asset, error) {
	return am.db.ListAssetsByOwner(userID)
}

// CreateAssetRequest represents a request to create an asset
type CreateAssetRequest struct {
	OwnerID       string  `json:"owner_id" binding:"required"`
	Name          string  `json:"name" binding:"required"`
	Description   string  `json:"description"`
	AssetType     string  `json:"asset_type" binding:"required"`
	Valuation     float64 `json:"valuation" binding:"required,gt=0"`
	Currency      string  `json:"currency" binding:"required"`
	DocumentsHash string  `json:"documents_hash"`
}

// Validate validates the create asset request
func (req *CreateAssetRequest) Validate() error {
	if req.OwnerID == "" {
		return errors.New("owner_id is required")
	}
	if req.Name == "" {
		return errors.New("name is required")
	}
	if req.AssetType == "" {
		return errors.New("asset_type is required")
	}
	if req.Valuation <= 0 {
		return errors.New("valuation must be greater than 0")
	}
	if req.Currency == "" {
		return errors.New("currency is required")
	}
	return nil
}

func getTokenStandard(chain string) string {
	switch chain {
	case "evm", "ethereum", "polygon", "bsc":
		return "ERC-20"
	case "solana":
		return "SPL"
	case "cosmos":
		return "IBC"
	default:
		return "unknown"
	}
}
