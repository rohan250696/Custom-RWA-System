package models

import (
	"time"
)

// User represents a user in the system
type User struct {
	ID           string    `json:"id" db:"id"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	FirstName    string    `json:"first_name" db:"first_name"`
	LastName     string    `json:"last_name" db:"last_name"`
	KYCStatus    string    `json:"kyc_status" db:"kyc_status"` // pending, approved, rejected
	WalletEVM    string    `json:"wallet_evm" db:"wallet_evm"`
	WalletSolana string    `json:"wallet_solana" db:"wallet_solana"`
	WalletCosmos string    `json:"wallet_cosmos" db:"wallet_cosmos"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

// Asset represents a real-world asset
type Asset struct {
	ID            string    `json:"id" db:"id"`
	OwnerID       string    `json:"owner_id" db:"owner_id"`
	Name          string    `json:"name" db:"name"`
	Description   string    `json:"description" db:"description"`
	AssetType     string    `json:"asset_type" db:"asset_type"` // real_estate, commodity, art, etc.
	Valuation     float64   `json:"valuation" db:"valuation"`
	Currency      string    `json:"currency" db:"currency"`
	Status        string    `json:"status" db:"status"` // pending, approved, tokenized, rejected
	DocumentsHash string    `json:"documents_hash" db:"documents_hash"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// TokenizedAsset represents a tokenized real-world asset on blockchain
type TokenizedAsset struct {
	ID              string    `json:"id" db:"id"`
	AssetID         string    `json:"asset_id" db:"asset_id"`
	Chain           string    `json:"chain" db:"chain"` // evm, solana, cosmos, custom
	TokenAddress    string    `json:"token_address" db:"token_address"`
	TokenStandard   string    `json:"token_standard" db:"token_standard"` // ERC-20, ERC-721, SPL, etc.
	TotalSupply     int64     `json:"total_supply" db:"total_supply"`
	Decimals        int       `json:"decimals" db:"decimals"`
	MintTxHash      string    `json:"mint_tx_hash" db:"mint_tx_hash"`
	DeployedAt      time.Time `json:"deployed_at" db:"deployed_at"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
}

// Transaction represents a blockchain transaction
type Transaction struct {
	ID               string    `json:"id" db:"id"`
	UserID           string    `json:"user_id" db:"user_id"`
	TokenizedAssetID string    `json:"tokenized_asset_id" db:"tokenized_asset_id"`
	Type             string    `json:"type" db:"type"` // mint, burn, transfer, stake
	Chain            string    `json:"chain" db:"chain"`
	TxHash           string    `json:"tx_hash" db:"tx_hash"`
	FromAddress      string    `json:"from_address" db:"from_address"`
	ToAddress        string    `json:"to_address" db:"to_address"`
	Amount           int64     `json:"amount" db:"amount"`
	Status           string    `json:"status" db:"status"` // pending, confirmed, failed
	BlockNumber      int64     `json:"block_number" db:"block_number"`
	GasUsed          int64     `json:"gas_used" db:"gas_used"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}

// KYCRecord represents KYC/AML compliance data
type KYCRecord struct {
	ID               string    `json:"id" db:"id"`
	UserID           string    `json:"user_id" db:"user_id"`
	DocumentType     string    `json:"document_type" db:"document_type"`
	DocumentNumber   string    `json:"document_number" db:"document_number"`
	DocumentHash     string    `json:"document_hash" db:"document_hash"`
	VerificationDate time.Time `json:"verification_date" db:"verification_date"`
	Status           string    `json:"status" db:"status"` // pending, approved, rejected
	Remarks          string    `json:"remarks" db:"remarks"`
	CreatedAt        time.Time `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}

// AuditLog represents an audit trail entry
type AuditLog struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	Action    string    `json:"action" db:"action"`
	Resource  string    `json:"resource" db:"resource"`
	Details   string    `json:"details" db:"details"`
	IPAddress string    `json:"ip_address" db:"ip_address"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// BlockchainEvent represents an event from blockchain
type BlockchainEvent struct {
	ID              string    `json:"id"`
	Chain           string    `json:"chain"`
	EventType       string    `json:"event_type"`
	ContractAddress string    `json:"contract_address"`
	TxHash          string    `json:"tx_hash"`
	BlockNumber     int64     `json:"block_number"`
	Data            string    `json:"data"`
	ProcessedAt     time.Time `json:"processed_at"`
	CreatedAt       time.Time `json:"created_at"`
}
