package core

import (
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rohanranjan/custom-rwa-system/adapters"
	"github.com/rohanranjan/custom-rwa-system/models"
)

// TransactionOrchestrator orchestrates blockchain transactions
type TransactionOrchestrator struct {
	adapterFactory adapters.AdapterFactory
	db             TransactionDatabaseInterface
	eventProcessor EventProcessorInterface
}

// TransactionDatabaseInterface defines transaction database operations
type TransactionDatabaseInterface interface {
	CreateTransaction(tx *models.Transaction) error
	UpdateTransaction(tx *models.Transaction) error
	GetTransaction(id string) (*models.Transaction, error)
	GetTransactionByHash(txHash string) (*models.Transaction, error)
	ListTransactionsByUser(userID string) ([]*models.Transaction, error)
}

// EventProcessorInterface defines event processing operations
type EventProcessorInterface interface {
	ProcessEvent(event *adapters.Event) error
}

// NewTransactionOrchestrator creates a new transaction orchestrator
func NewTransactionOrchestrator(
	adapterFactory adapters.AdapterFactory,
	db TransactionDatabaseInterface,
	eventProcessor EventProcessorInterface,
) *TransactionOrchestrator {
	return &TransactionOrchestrator{
		adapterFactory: adapterFactory,
		db:             db,
		eventProcessor: eventProcessor,
	}
}

// TokenizeAsset tokenizes an asset on the blockchain
func (to *TransactionOrchestrator) TokenizeAsset(req *TokenizeAssetRequest) (*TokenizeAssetResponse, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// Get blockchain adapter
	adapter, err := to.adapterFactory.CreateAdapter(req.Chain)
	if err != nil {
		return nil, fmt.Errorf("failed to create adapter: %w", err)
	}

	// Deploy token
	tokenAddress, err := adapter.DeployToken(req.Name, req.Symbol, req.TotalSupply, req.Decimals)
	if err != nil {
		return nil, fmt.Errorf("failed to deploy token: %w", err)
	}

	// Mint initial supply
	mintTxHash, err := adapter.MintToken(tokenAddress, req.RecipientAddress, req.TotalSupply)
	if err != nil {
		return nil, fmt.Errorf("failed to mint tokens: %w", err)
	}

	// Create transaction record
	tx := &models.Transaction{
		ID:               uuid.New().String(),
		UserID:           req.UserID,
		TokenizedAssetID: req.AssetID,
		Type:             "mint",
		Chain:            req.Chain,
		TxHash:           mintTxHash,
		FromAddress:      "",
		ToAddress:        req.RecipientAddress,
		Amount:           req.TotalSupply,
		Status:           "pending",
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}

	if err := to.db.CreateTransaction(tx); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Start monitoring transaction
	go to.monitorTransaction(adapter, tx)

	return &TokenizeAssetResponse{
		TokenAddress: tokenAddress,
		TxHash:       mintTxHash,
		Chain:        req.Chain,
	}, nil
}

// TransferToken transfers tokens between addresses
func (to *TransactionOrchestrator) TransferToken(req *TransferTokenRequest) (*TransferTokenResponse, error) {
	if err := req.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	adapter, err := to.adapterFactory.CreateAdapter(req.Chain)
	if err != nil {
		return nil, fmt.Errorf("failed to create adapter: %w", err)
	}

	txHash, err := adapter.TransferToken(req.TokenAddress, req.FromAddress, req.ToAddress, req.Amount)
	if err != nil {
		return nil, fmt.Errorf("failed to transfer tokens: %w", err)
	}

	tx := &models.Transaction{
		ID:          uuid.New().String(),
		UserID:      req.UserID,
		Type:        "transfer",
		Chain:       req.Chain,
		TxHash:      txHash,
		FromAddress: req.FromAddress,
		ToAddress:   req.ToAddress,
		Amount:      req.Amount,
		Status:      "pending",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := to.db.CreateTransaction(tx); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	go to.monitorTransaction(adapter, tx)

	return &TransferTokenResponse{
		TxHash: txHash,
		Chain:  req.Chain,
	}, nil
}

// GetBalance retrieves token balance for an address
func (to *TransactionOrchestrator) GetBalance(chain, tokenAddress, address string) (int64, error) {
	adapter, err := to.adapterFactory.CreateAdapter(chain)
	if err != nil {
		return 0, fmt.Errorf("failed to create adapter: %w", err)
	}

	balance, err := adapter.GetBalance(tokenAddress, address)
	if err != nil {
		return 0, fmt.Errorf("failed to get balance: %w", err)
	}

	return balance, nil
}

// monitorTransaction monitors a transaction and updates its status
func (to *TransactionOrchestrator) monitorTransaction(adapter adapters.BlockchainAdapter, tx *models.Transaction) {
	maxAttempts := 60
	attempts := 0

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		attempts++
		if attempts > maxAttempts {
			tx.Status = "failed"
			tx.UpdatedAt = time.Now()
			to.db.UpdateTransaction(tx)
			return
		}

		details, err := adapter.GetTransaction(tx.TxHash)
		if err != nil {
			continue
		}

		if details.Status == "confirmed" {
			tx.Status = "confirmed"
			tx.BlockNumber = details.BlockNumber
			tx.GasUsed = details.GasUsed
			tx.UpdatedAt = time.Now()
			to.db.UpdateTransaction(tx)
			return
		} else if details.Status == "failed" {
			tx.Status = "failed"
			tx.UpdatedAt = time.Now()
			to.db.UpdateTransaction(tx)
			return
		}
	}
}

// TokenizeAssetRequest represents a request to tokenize an asset
type TokenizeAssetRequest struct {
	UserID           string `json:"user_id" binding:"required"`
	AssetID          string `json:"asset_id" binding:"required"`
	Chain            string `json:"chain" binding:"required"`
	Name             string `json:"name" binding:"required"`
	Symbol           string `json:"symbol" binding:"required"`
	TotalSupply      int64  `json:"total_supply" binding:"required,gt=0"`
	Decimals         int    `json:"decimals" binding:"required,gte=0,lte=18"`
	RecipientAddress string `json:"recipient_address" binding:"required"`
}

func (req *TokenizeAssetRequest) Validate() error {
	if req.UserID == "" {
		return errors.New("user_id is required")
	}
	if req.AssetID == "" {
		return errors.New("asset_id is required")
	}
	if req.Chain == "" {
		return errors.New("chain is required")
	}
	if req.TotalSupply <= 0 {
		return errors.New("total_supply must be greater than 0")
	}
	return nil
}

// TokenizeAssetResponse represents the response from tokenizing an asset
type TokenizeAssetResponse struct {
	TokenAddress string `json:"token_address"`
	TxHash       string `json:"tx_hash"`
	Chain        string `json:"chain"`
}

// TransferTokenRequest represents a token transfer request
type TransferTokenRequest struct {
	UserID       string `json:"user_id" binding:"required"`
	Chain        string `json:"chain" binding:"required"`
	TokenAddress string `json:"token_address" binding:"required"`
	FromAddress  string `json:"from_address" binding:"required"`
	ToAddress    string `json:"to_address" binding:"required"`
	Amount       int64  `json:"amount" binding:"required,gt=0"`
}

func (req *TransferTokenRequest) Validate() error {
	if req.UserID == "" {
		return errors.New("user_id is required")
	}
	if req.Chain == "" {
		return errors.New("chain is required")
	}
	if req.Amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	return nil
}

// TransferTokenResponse represents the response from a token transfer
type TransferTokenResponse struct {
	TxHash string `json:"tx_hash"`
	Chain  string `json:"chain"`
}
