package database

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
	"github.com/rohanranjan/custom-rwa-system/models"
)

// PostgresDB represents a PostgreSQL database connection
type PostgresDB struct {
	db *sql.DB
}

// NewPostgresDB creates a new PostgreSQL database connection
func NewPostgresDB(dsn string) (*PostgresDB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Initialize schema (in production, use migrations)
	if err := initSchema(db); err != nil {
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return &PostgresDB{db: db}, nil
}

// Close closes the database connection
func (p *PostgresDB) Close() error {
	return p.db.Close()
}

// initSchema creates the database tables
func initSchema(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id VARCHAR(255) PRIMARY KEY,
		email VARCHAR(255) UNIQUE NOT NULL,
		password_hash VARCHAR(255) NOT NULL,
		first_name VARCHAR(255),
		last_name VARCHAR(255),
		kyc_status VARCHAR(50) DEFAULT 'pending',
		wallet_evm VARCHAR(255),
		wallet_solana VARCHAR(255),
		wallet_cosmos VARCHAR(255),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS assets (
		id VARCHAR(255) PRIMARY KEY,
		owner_id VARCHAR(255) REFERENCES users(id),
		name VARCHAR(255) NOT NULL,
		description TEXT,
		asset_type VARCHAR(100),
		valuation DECIMAL(20, 2),
		currency VARCHAR(10),
		status VARCHAR(50) DEFAULT 'pending',
		documents_hash VARCHAR(255),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS tokenized_assets (
		id VARCHAR(255) PRIMARY KEY,
		asset_id VARCHAR(255) REFERENCES assets(id),
		chain VARCHAR(50),
		token_address VARCHAR(255),
		token_standard VARCHAR(50),
		total_supply BIGINT,
		decimals INT,
		mint_tx_hash VARCHAR(255),
		deployed_at TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS transactions (
		id VARCHAR(255) PRIMARY KEY,
		user_id VARCHAR(255) REFERENCES users(id),
		tokenized_asset_id VARCHAR(255),
		type VARCHAR(50),
		chain VARCHAR(50),
		tx_hash VARCHAR(255),
		from_address VARCHAR(255),
		to_address VARCHAR(255),
		amount BIGINT,
		status VARCHAR(50) DEFAULT 'pending',
		block_number BIGINT,
		gas_used BIGINT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS blockchain_events (
		id VARCHAR(255) PRIMARY KEY,
		chain VARCHAR(50),
		event_type VARCHAR(100),
		contract_address VARCHAR(255),
		tx_hash VARCHAR(255),
		block_number BIGINT,
		data TEXT,
		processed_at TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS kyc_records (
		id VARCHAR(255) PRIMARY KEY,
		user_id VARCHAR(255) REFERENCES users(id),
		document_type VARCHAR(100),
		document_number VARCHAR(255),
		document_hash VARCHAR(255),
		verification_date TIMESTAMP,
		status VARCHAR(50) DEFAULT 'pending',
		remarks TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS audit_logs (
		id VARCHAR(255) PRIMARY KEY,
		user_id VARCHAR(255),
		action VARCHAR(255),
		resource VARCHAR(255),
		details TEXT,
		ip_address VARCHAR(50),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_assets_owner_id ON assets(owner_id);
	CREATE INDEX IF NOT EXISTS idx_transactions_user_id ON transactions(user_id);
	CREATE INDEX IF NOT EXISTS idx_transactions_tx_hash ON transactions(tx_hash);
	CREATE INDEX IF NOT EXISTS idx_blockchain_events_tx_hash ON blockchain_events(tx_hash);
	`

	_, err := db.Exec(schema)
	return err
}

// User operations
func (p *PostgresDB) CreateUser(user *models.User) error {
	query := `
		INSERT INTO users (id, email, password_hash, first_name, last_name, kyc_status, wallet_evm, wallet_solana, wallet_cosmos, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := p.db.Exec(query, user.ID, user.Email, user.PasswordHash, user.FirstName, user.LastName, 
		user.KYCStatus, user.WalletEVM, user.WalletSolana, user.WalletCosmos, user.CreatedAt, user.UpdatedAt)
	return err
}

func (p *PostgresDB) GetUserByEmail(email string) (*models.User, error) {
	query := `SELECT id, email, password_hash, first_name, last_name, kyc_status, wallet_evm, wallet_solana, wallet_cosmos, created_at, updated_at FROM users WHERE email = $1`
	
	user := &models.User{}
	err := p.db.QueryRow(query, email).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.FirstName, &user.LastName,
		&user.KYCStatus, &user.WalletEVM, &user.WalletSolana, &user.WalletCosmos,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	return user, err
}

func (p *PostgresDB) GetUserByID(id string) (*models.User, error) {
	query := `SELECT id, email, password_hash, first_name, last_name, kyc_status, wallet_evm, wallet_solana, wallet_cosmos, created_at, updated_at FROM users WHERE id = $1`
	
	user := &models.User{}
	err := p.db.QueryRow(query, id).Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.FirstName, &user.LastName,
		&user.KYCStatus, &user.WalletEVM, &user.WalletSolana, &user.WalletCosmos,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	return user, err
}

func (p *PostgresDB) UpdateUser(user *models.User) error {
	query := `
		UPDATE users 
		SET first_name = $1, last_name = $2, kyc_status = $3, wallet_evm = $4, wallet_solana = $5, wallet_cosmos = $6, updated_at = $7
		WHERE id = $8
	`
	_, err := p.db.Exec(query, user.FirstName, user.LastName, user.KYCStatus, 
		user.WalletEVM, user.WalletSolana, user.WalletCosmos, user.UpdatedAt, user.ID)
	return err
}

// Asset operations
func (p *PostgresDB) CreateAsset(asset *models.Asset) error {
	query := `
		INSERT INTO assets (id, owner_id, name, description, asset_type, valuation, currency, status, documents_hash, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	`
	_, err := p.db.Exec(query, asset.ID, asset.OwnerID, asset.Name, asset.Description, asset.AssetType,
		asset.Valuation, asset.Currency, asset.Status, asset.DocumentsHash, asset.CreatedAt, asset.UpdatedAt)
	return err
}

func (p *PostgresDB) GetAsset(id string) (*models.Asset, error) {
	query := `SELECT id, owner_id, name, description, asset_type, valuation, currency, status, documents_hash, created_at, updated_at FROM assets WHERE id = $1`
	
	asset := &models.Asset{}
	err := p.db.QueryRow(query, id).Scan(
		&asset.ID, &asset.OwnerID, &asset.Name, &asset.Description, &asset.AssetType,
		&asset.Valuation, &asset.Currency, &asset.Status, &asset.DocumentsHash,
		&asset.CreatedAt, &asset.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("asset not found")
	}
	return asset, err
}

func (p *PostgresDB) UpdateAsset(asset *models.Asset) error {
	query := `
		UPDATE assets 
		SET name = $1, description = $2, asset_type = $3, valuation = $4, currency = $5, status = $6, updated_at = $7
		WHERE id = $8
	`
	_, err := p.db.Exec(query, asset.Name, asset.Description, asset.AssetType, 
		asset.Valuation, asset.Currency, asset.Status, asset.UpdatedAt, asset.ID)
	return err
}

func (p *PostgresDB) ListAssetsByOwner(ownerID string) ([]*models.Asset, error) {
	query := `SELECT id, owner_id, name, description, asset_type, valuation, currency, status, documents_hash, created_at, updated_at FROM assets WHERE owner_id = $1 ORDER BY created_at DESC`
	
	rows, err := p.db.Query(query, ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	assets := []*models.Asset{}
	for rows.Next() {
		asset := &models.Asset{}
		err := rows.Scan(
			&asset.ID, &asset.OwnerID, &asset.Name, &asset.Description, &asset.AssetType,
			&asset.Valuation, &asset.Currency, &asset.Status, &asset.DocumentsHash,
			&asset.CreatedAt, &asset.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		assets = append(assets, asset)
	}
	return assets, nil
}

// TokenizedAsset operations
func (p *PostgresDB) CreateTokenizedAsset(ta *models.TokenizedAsset) error {
	query := `
		INSERT INTO tokenized_assets (id, asset_id, chain, token_address, token_standard, total_supply, decimals, mint_tx_hash, deployed_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`
	_, err := p.db.Exec(query, ta.ID, ta.AssetID, ta.Chain, ta.TokenAddress, ta.TokenStandard,
		ta.TotalSupply, ta.Decimals, ta.MintTxHash, ta.DeployedAt, ta.CreatedAt)
	return err
}

func (p *PostgresDB) GetTokenizedAssetByAssetID(assetID string) (*models.TokenizedAsset, error) {
	query := `SELECT id, asset_id, chain, token_address, token_standard, total_supply, decimals, mint_tx_hash, deployed_at, created_at FROM tokenized_assets WHERE asset_id = $1`
	
	ta := &models.TokenizedAsset{}
	err := p.db.QueryRow(query, assetID).Scan(
		&ta.ID, &ta.AssetID, &ta.Chain, &ta.TokenAddress, &ta.TokenStandard,
		&ta.TotalSupply, &ta.Decimals, &ta.MintTxHash, &ta.DeployedAt, &ta.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("tokenized asset not found")
	}
	return ta, err
}

// Transaction operations
func (p *PostgresDB) CreateTransaction(tx *models.Transaction) error {
	query := `
		INSERT INTO transactions (id, user_id, tokenized_asset_id, type, chain, tx_hash, from_address, to_address, amount, status, block_number, gas_used, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`
	_, err := p.db.Exec(query, tx.ID, tx.UserID, tx.TokenizedAssetID, tx.Type, tx.Chain, tx.TxHash,
		tx.FromAddress, tx.ToAddress, tx.Amount, tx.Status, tx.BlockNumber, tx.GasUsed, tx.CreatedAt, tx.UpdatedAt)
	return err
}

func (p *PostgresDB) UpdateTransaction(tx *models.Transaction) error {
	query := `
		UPDATE transactions 
		SET status = $1, block_number = $2, gas_used = $3, updated_at = $4
		WHERE id = $5
	`
	_, err := p.db.Exec(query, tx.Status, tx.BlockNumber, tx.GasUsed, tx.UpdatedAt, tx.ID)
	return err
}

func (p *PostgresDB) GetTransaction(id string) (*models.Transaction, error) {
	query := `SELECT id, user_id, tokenized_asset_id, type, chain, tx_hash, from_address, to_address, amount, status, block_number, gas_used, created_at, updated_at FROM transactions WHERE id = $1`
	
	tx := &models.Transaction{}
	err := p.db.QueryRow(query, id).Scan(
		&tx.ID, &tx.UserID, &tx.TokenizedAssetID, &tx.Type, &tx.Chain, &tx.TxHash,
		&tx.FromAddress, &tx.ToAddress, &tx.Amount, &tx.Status, &tx.BlockNumber,
		&tx.GasUsed, &tx.CreatedAt, &tx.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("transaction not found")
	}
	return tx, err
}

func (p *PostgresDB) GetTransactionByHash(txHash string) (*models.Transaction, error) {
	query := `SELECT id, user_id, tokenized_asset_id, type, chain, tx_hash, from_address, to_address, amount, status, block_number, gas_used, created_at, updated_at FROM transactions WHERE tx_hash = $1`
	
	tx := &models.Transaction{}
	err := p.db.QueryRow(query, txHash).Scan(
		&tx.ID, &tx.UserID, &tx.TokenizedAssetID, &tx.Type, &tx.Chain, &tx.TxHash,
		&tx.FromAddress, &tx.ToAddress, &tx.Amount, &tx.Status, &tx.BlockNumber,
		&tx.GasUsed, &tx.CreatedAt, &tx.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("transaction not found")
	}
	return tx, err
}

func (p *PostgresDB) ListTransactionsByUser(userID string) ([]*models.Transaction, error) {
	query := `SELECT id, user_id, tokenized_asset_id, type, chain, tx_hash, from_address, to_address, amount, status, block_number, gas_used, created_at, updated_at FROM transactions WHERE user_id = $1 ORDER BY created_at DESC`
	
	rows, err := p.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	transactions := []*models.Transaction{}
	for rows.Next() {
		tx := &models.Transaction{}
		err := rows.Scan(
			&tx.ID, &tx.UserID, &tx.TokenizedAssetID, &tx.Type, &tx.Chain, &tx.TxHash,
			&tx.FromAddress, &tx.ToAddress, &tx.Amount, &tx.Status, &tx.BlockNumber,
			&tx.GasUsed, &tx.CreatedAt, &tx.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, tx)
	}
	return transactions, nil
}

// BlockchainEvent operations
func (p *PostgresDB) CreateBlockchainEvent(event *models.BlockchainEvent) error {
	query := `
		INSERT INTO blockchain_events (id, chain, event_type, contract_address, tx_hash, block_number, data, processed_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := p.db.Exec(query, event.ID, event.Chain, event.EventType, event.ContractAddress,
		event.TxHash, event.BlockNumber, event.Data, event.ProcessedAt, event.CreatedAt)
	return err
}

func (p *PostgresDB) GetBlockchainEvent(id string) (*models.BlockchainEvent, error) {
	query := `SELECT id, chain, event_type, contract_address, tx_hash, block_number, data, processed_at, created_at FROM blockchain_events WHERE id = $1`
	
	event := &models.BlockchainEvent{}
	err := p.db.QueryRow(query, id).Scan(
		&event.ID, &event.Chain, &event.EventType, &event.ContractAddress, &event.TxHash,
		&event.BlockNumber, &event.Data, &event.ProcessedAt, &event.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("event not found")
	}
	return event, err
}
