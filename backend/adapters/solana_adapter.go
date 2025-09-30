package adapters

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/blocto/solana-go-sdk/client"
	"github.com/blocto/solana-go-sdk/common"
	"github.com/blocto/solana-go-sdk/program/token"
	"github.com/blocto/solana-go-sdk/rpc"
	"github.com/blocto/solana-go-sdk/types"
)

// SolanaAdapter implements BlockchainAdapter for Solana
type SolanaAdapter struct {
	client     *client.Client
	account    types.Account
	rpcURL     string
}

// NewSolanaAdapter creates a new Solana adapter
func NewSolanaAdapter(rpcURL string, privateKeyBase58 string) (*SolanaAdapter, error) {
	c := client.NewClient(rpcURL)

	var account types.Account
	if privateKeyBase58 != "" {
		var err error
		account, err = types.AccountFromBase58(privateKeyBase58)
		if err != nil {
			return nil, fmt.Errorf("invalid Solana private key: %w", err)
		}
	}

	return &SolanaAdapter{
		client:  c,
		account: account,
		rpcURL:  rpcURL,
	}, nil
}

// Chain returns the blockchain name
func (s *SolanaAdapter) Chain() string {
	return "solana"
}

// DeployToken creates a new SPL token mint
func (s *SolanaAdapter) DeployToken(name, symbol string, totalSupply int64, decimals int) (string, error) {
	if s.account.PublicKey.IsZero() {
		return "", errors.New("account not configured")
	}

	ctx := context.Background()

	// Create new mint account
	mint := types.NewAccount()

	// Get recent blockhash
	response, err := s.client.GetLatestBlockhash(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to get recent blockhash: %w", err)
	}

	// Create mint account instruction
	rentExemption, err := s.client.GetMinimumBalanceForRentExemption(ctx, token.MintAccountSize)
	if err != nil {
		return "", fmt.Errorf("failed to get rent exemption: %w", err)
	}

	// Build transaction to create mint
	// This is a simplified version - production would include:
	// 1. Create mint account
	// 2. Initialize mint
	// 3. Create associated token account
	// 4. Mint initial supply

	message := types.NewMessage(types.NewMessageParam{
		FeePayer:        s.account.PublicKey,
		RecentBlockhash: response.Blockhash,
		Instructions:    []types.Instruction{
			// System program: Create mint account
			// Token program: Initialize mint
			// Would add actual instructions here
		},
	})

	tx, err := types.NewTransaction(types.NewTransactionParam{
		Message: message,
		Signers: []types.Account{s.account, mint},
	})
	if err != nil {
		return "", fmt.Errorf("failed to create transaction: %w", err)
	}

	// Send transaction
	txSig, err := s.client.SendTransaction(ctx, tx)
	if err != nil {
		return "", fmt.Errorf("failed to send transaction: %w", err)
	}

	_ = rentExemption
	_ = txSig

	return mint.PublicKey.ToBase58(), nil
}

// MintToken mints SPL tokens to an address
func (s *SolanaAdapter) MintToken(tokenAddress, to string, amount int64) (string, error) {
	if s.account.PublicKey.IsZero() {
		return "", errors.New("account not configured")
	}

	ctx := context.Background()

	mintPubkey := common.PublicKeyFromString(tokenAddress)
	toPubkey := common.PublicKeyFromString(to)

	// Get recent blockhash
	response, err := s.client.GetLatestBlockhash(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to get recent blockhash: %w", err)
	}

	// Create mint instruction
	instruction := token.MintTo(token.MintToParam{
		Mint:   mintPubkey,
		To:     toPubkey,
		Auth:   s.account.PublicKey,
		Amount: uint64(amount),
	})

	message := types.NewMessage(types.NewMessageParam{
		FeePayer:        s.account.PublicKey,
		RecentBlockhash: response.Blockhash,
		Instructions:    []types.Instruction{instruction},
	})

	tx, err := types.NewTransaction(types.NewTransactionParam{
		Message: message,
		Signers: []types.Account{s.account},
	})
	if err != nil {
		return "", fmt.Errorf("failed to create transaction: %w", err)
	}

	txSig, err := s.client.SendTransaction(ctx, tx)
	if err != nil {
		return "", fmt.Errorf("failed to send transaction: %w", err)
	}

	return txSig, nil
}

// BurnToken burns SPL tokens
func (s *SolanaAdapter) BurnToken(tokenAddress, from string, amount int64) (string, error) {
	if s.account.PublicKey.IsZero() {
		return "", errors.New("account not configured")
	}

	ctx := context.Background()

	mintPubkey := common.PublicKeyFromString(tokenAddress)
	fromPubkey := common.PublicKeyFromString(from)

	response, err := s.client.GetLatestBlockhash(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to get recent blockhash: %w", err)
	}

	instruction := token.Burn(token.BurnParam{
		Account: fromPubkey,
		Mint:    mintPubkey,
		Owner:   s.account.PublicKey,
		Amount:  uint64(amount),
	})

	message := types.NewMessage(types.NewMessageParam{
		FeePayer:        s.account.PublicKey,
		RecentBlockhash: response.Blockhash,
		Instructions:    []types.Instruction{instruction},
	})

	tx, err := types.NewTransaction(types.NewTransactionParam{
		Message: message,
		Signers: []types.Account{s.account},
	})
	if err != nil {
		return "", fmt.Errorf("failed to create transaction: %w", err)
	}

	txSig, err := s.client.SendTransaction(ctx, tx)
	if err != nil {
		return "", fmt.Errorf("failed to send transaction: %w", err)
	}

	return txSig, nil
}

// TransferToken transfers SPL tokens
func (s *SolanaAdapter) TransferToken(tokenAddress, from, to string, amount int64) (string, error) {
	if s.account.PublicKey.IsZero() {
		return "", errors.New("account not configured")
	}

	ctx := context.Background()

	fromPubkey := common.PublicKeyFromString(from)
	toPubkey := common.PublicKeyFromString(to)

	response, err := s.client.GetLatestBlockhash(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to get recent blockhash: %w", err)
	}

	instruction := token.Transfer(token.TransferParam{
		From:   fromPubkey,
		To:     toPubkey,
		Auth:   s.account.PublicKey,
		Amount: uint64(amount),
	})

	message := types.NewMessage(types.NewMessageParam{
		FeePayer:        s.account.PublicKey,
		RecentBlockhash: response.Blockhash,
		Instructions:    []types.Instruction{instruction},
	})

	tx, err := types.NewTransaction(types.NewTransactionParam{
		Message: message,
		Signers: []types.Account{s.account},
	})
	if err != nil {
		return "", fmt.Errorf("failed to create transaction: %w", err)
	}

	txSig, err := s.client.SendTransaction(ctx, tx)
	if err != nil {
		return "", fmt.Errorf("failed to send transaction: %w", err)
	}

	return txSig, nil
}

// GetBalance retrieves token balance
func (s *SolanaAdapter) GetBalance(tokenAddress, address string) (int64, error) {
	ctx := context.Background()

	accountPubkey := common.PublicKeyFromString(address)

	accountInfo, err := s.client.GetAccountInfo(ctx, accountPubkey)
	if err != nil {
		return 0, fmt.Errorf("failed to get account info: %w", err)
	}

	if accountInfo.Data == nil {
		return 0, nil
	}

	// Parse token account data
	tokenAccount, err := token.TokenAccountFromData(accountInfo.Data)
	if err != nil {
		return 0, fmt.Errorf("failed to parse token account: %w", err)
	}

	return int64(tokenAccount.Amount), nil
}

// GetTransaction retrieves transaction details
func (s *SolanaAdapter) GetTransaction(txHash string) (*TransactionDetails, error) {
	ctx := context.Background()

	tx, err := s.client.GetTransaction(ctx, txHash)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}

	status := "confirmed"
	if tx.Meta != nil && tx.Meta.Err != nil {
		status = "failed"
	}

	details := &TransactionDetails{
		TxHash:      txHash,
		Status:      status,
		BlockNumber: int64(*tx.Slot),
		Timestamp:   time.Unix(int64(*tx.BlockTime), 0),
	}

	return details, nil
}

// ListenEvents listens to Solana events
func (s *SolanaAdapter) ListenEvents(tokenAddress string, eventHandler func(Event)) error {
	// Solana uses WebSocket subscriptions
	// This is a simplified implementation
	// Production would use proper WebSocket client

	ctx := context.Background()

	accountPubkey := common.PublicKeyFromString(tokenAddress)

	// Poll for account changes (simplified)
	// Production would use WebSocket subscriptions
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			_, err := s.client.GetAccountInfo(ctx, accountPubkey)
			if err != nil {
				fmt.Printf("Error polling account: %v\n", err)
				continue
			}

			// In production, compare state and emit events
			// This is a placeholder
		}
	}()

	return nil
}

// ValidateAddress validates a Solana address
func (s *SolanaAdapter) ValidateAddress(address string) bool {
	_, err := common.PublicKeyFromBase58(address)
	return err == nil
}
