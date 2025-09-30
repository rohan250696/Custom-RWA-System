package adapters

import (
	"context"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// EVMAdapter implements BlockchainAdapter for EVM-compatible chains
type EVMAdapter struct {
	client     *ethclient.Client
	privateKey *ecdsa.PrivateKey
	chainID    *big.Int
	rpcURL     string
}

// NewEVMAdapter creates a new EVM adapter
func NewEVMAdapter(rpcURL string, privateKeyHex string, chainID int64) (*EVMAdapter, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to EVM RPC: %w", err)
	}

	var privateKey *ecdsa.PrivateKey
	if privateKeyHex != "" {
		// Remove 0x prefix if present
		privateKeyHex = strings.TrimPrefix(privateKeyHex, "0x")
		privateKey, err = crypto.HexToECDSA(privateKeyHex)
		if err != nil {
			return nil, fmt.Errorf("invalid private key: %w", err)
		}
	}

	return &EVMAdapter{
		client:     client,
		privateKey: privateKey,
		chainID:    big.NewInt(chainID),
		rpcURL:     rpcURL,
	}, nil
}

// Chain returns the blockchain name
func (e *EVMAdapter) Chain() string {
	return "evm"
}

// DeployToken deploys a new ERC-20 token contract
func (e *EVMAdapter) DeployToken(name, symbol string, totalSupply int64, decimals int) (string, error) {
	if e.privateKey == nil {
		return "", errors.New("private key not configured")
	}

	// In production, you would use the actual contract bytecode and ABI
	// This is a simplified example
	ctx := context.Background()

	fromAddress := crypto.PubkeyToAddress(e.privateKey.PublicKey)
	nonce, err := e.client.PendingNonceAt(ctx, fromAddress)
	if err != nil {
		return "", fmt.Errorf("failed to get nonce: %w", err)
	}

	gasPrice, err := e.client.SuggestGasPrice(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to suggest gas price: %w", err)
	}

	// Simplified deployment - in production, use actual contract deployment
	// This would involve:
	// 1. Loading contract bytecode and ABI
	// 2. Creating deployment transaction with constructor args
	// 3. Signing and sending transaction
	// 4. Waiting for confirmation

	// Placeholder implementation
	return fmt.Sprintf("0x%x", crypto.Keccak256([]byte(fmt.Sprintf("%s-%s-%d", name, symbol, time.Now().Unix())))), nil
}

// MintToken mints new tokens (requires minter role)
func (e *EVMAdapter) MintToken(tokenAddress, to string, amount int64) (string, error) {
	if e.privateKey == nil {
		return "", errors.New("private key not configured")
	}

	ctx := context.Background()

	// ERC-20 mint function ABI: mint(address to, uint256 amount)
	// In production, load from actual contract ABI
	mintABI := `[{"inputs":[{"internalType":"address","name":"to","type":"address"},{"internalType":"uint256","name":"amount","type":"uint256"}],"name":"mint","outputs":[],"stateMutability":"nonpayable","type":"function"}]`

	contractABI, err := abi.JSON(strings.NewReader(mintABI))
	if err != nil {
		return "", fmt.Errorf("failed to parse ABI: %w", err)
	}

	toAddress := common.HexToAddress(to)
	amountBig := big.NewInt(amount)

	data, err := contractABI.Pack("mint", toAddress, amountBig)
	if err != nil {
		return "", fmt.Errorf("failed to pack data: %w", err)
	}

	fromAddress := crypto.PubkeyToAddress(e.privateKey.PublicKey)
	nonce, err := e.client.PendingNonceAt(ctx, fromAddress)
	if err != nil {
		return "", fmt.Errorf("failed to get nonce: %w", err)
	}

	gasPrice, err := e.client.SuggestGasPrice(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to suggest gas price: %w", err)
	}

	contractAddr := common.HexToAddress(tokenAddress)
	gasLimit := uint64(100000) // Estimate in production

	tx := types.NewTransaction(nonce, contractAddr, big.NewInt(0), gasLimit, gasPrice, data)

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(e.chainID), e.privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign transaction: %w", err)
	}

	err = e.client.SendTransaction(ctx, signedTx)
	if err != nil {
		return "", fmt.Errorf("failed to send transaction: %w", err)
	}

	return signedTx.Hash().Hex(), nil
}

// BurnToken burns tokens from an address
func (e *EVMAdapter) BurnToken(tokenAddress, from string, amount int64) (string, error) {
	if e.privateKey == nil {
		return "", errors.New("private key not configured")
	}

	// Similar to MintToken but calls burn function
	// Implementation follows similar pattern
	return "", errors.New("burn not implemented yet")
}

// TransferToken transfers tokens between addresses
func (e *EVMAdapter) TransferToken(tokenAddress, from, to string, amount int64) (string, error) {
	if e.privateKey == nil {
		return "", errors.New("private key not configured")
	}

	ctx := context.Background()

	// ERC-20 transfer function ABI
	transferABI := `[{"inputs":[{"internalType":"address","name":"to","type":"address"},{"internalType":"uint256","name":"amount","type":"uint256"}],"name":"transfer","outputs":[{"internalType":"bool","name":"","type":"bool"}],"stateMutability":"nonpayable","type":"function"}]`

	contractABI, err := abi.JSON(strings.NewReader(transferABI))
	if err != nil {
		return "", fmt.Errorf("failed to parse ABI: %w", err)
	}

	toAddress := common.HexToAddress(to)
	amountBig := big.NewInt(amount)

	data, err := contractABI.Pack("transfer", toAddress, amountBig)
	if err != nil {
		return "", fmt.Errorf("failed to pack data: %w", err)
	}

	fromAddress := crypto.PubkeyToAddress(e.privateKey.PublicKey)
	nonce, err := e.client.PendingNonceAt(ctx, fromAddress)
	if err != nil {
		return "", fmt.Errorf("failed to get nonce: %w", err)
	}

	gasPrice, err := e.client.SuggestGasPrice(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to suggest gas price: %w", err)
	}

	contractAddr := common.HexToAddress(tokenAddress)
	gasLimit := uint64(65000)

	tx := types.NewTransaction(nonce, contractAddr, big.NewInt(0), gasLimit, gasPrice, data)

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(e.chainID), e.privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign transaction: %w", err)
	}

	err = e.client.SendTransaction(ctx, signedTx)
	if err != nil {
		return "", fmt.Errorf("failed to send transaction: %w", err)
	}

	return signedTx.Hash().Hex(), nil
}

// GetBalance retrieves the token balance for an address
func (e *EVMAdapter) GetBalance(tokenAddress, address string) (int64, error) {
	ctx := context.Background()

	// ERC-20 balanceOf function ABI
	balanceOfABI := `[{"inputs":[{"internalType":"address","name":"account","type":"address"}],"name":"balanceOf","outputs":[{"internalType":"uint256","name":"","type":"uint256"}],"stateMutability":"view","type":"function"}]`

	contractABI, err := abi.JSON(strings.NewReader(balanceOfABI))
	if err != nil {
		return 0, fmt.Errorf("failed to parse ABI: %w", err)
	}

	accountAddress := common.HexToAddress(address)
	data, err := contractABI.Pack("balanceOf", accountAddress)
	if err != nil {
		return 0, fmt.Errorf("failed to pack data: %w", err)
	}

	contractAddr := common.HexToAddress(tokenAddress)
	msg := ethereum.CallMsg{
		To:   &contractAddr,
		Data: data,
	}

	result, err := e.client.CallContract(ctx, msg, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to call contract: %w", err)
	}

	balance := new(big.Int)
	balance.SetBytes(result)

	return balance.Int64(), nil
}

// GetTransaction retrieves transaction details
func (e *EVMAdapter) GetTransaction(txHash string) (*TransactionDetails, error) {
	ctx := context.Background()

	hash := common.HexToHash(txHash)
	tx, isPending, err := e.client.TransactionByHash(ctx, hash)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}

	receipt, err := e.client.TransactionReceipt(ctx, hash)
	if err != nil && !isPending {
		return nil, fmt.Errorf("failed to get receipt: %w", err)
	}

	status := "pending"
	if !isPending && receipt != nil {
		if receipt.Status == 1 {
			status = "confirmed"
		} else {
			status = "failed"
		}
	}

	details := &TransactionDetails{
		TxHash: txHash,
		Status: status,
	}

	if receipt != nil {
		details.BlockNumber = receipt.BlockNumber.Int64()
		details.GasUsed = int64(receipt.GasUsed)
	}

	msg, err := tx.AsMessage(types.NewEIP155Signer(e.chainID), nil)
	if err == nil {
		details.From = msg.From().Hex()
		if tx.To() != nil {
			details.To = tx.To().Hex()
		}
		details.Value = tx.Value().Int64()
	}

	return details, nil
}

// ListenEvents listens to blockchain events
func (e *EVMAdapter) ListenEvents(tokenAddress string, eventHandler func(Event)) error {
	ctx := context.Background()

	contractAddr := common.HexToAddress(tokenAddress)
	query := ethereum.FilterQuery{
		Addresses: []common.Address{contractAddr},
	}

	logs := make(chan types.Log)
	sub, err := e.client.SubscribeFilterLogs(ctx, query, logs)
	if err != nil {
		return fmt.Errorf("failed to subscribe to logs: %w", err)
	}

	go func() {
		for {
			select {
			case err := <-sub.Err():
				fmt.Printf("Subscription error: %v\n", err)
				return
			case vLog := <-logs:
				event := Event{
					Chain:           "evm",
					ContractAddress: vLog.Address.Hex(),
					TxHash:          vLog.TxHash.Hex(),
					BlockNumber:     int64(vLog.BlockNumber),
					Timestamp:       time.Now(),
					RawData: map[string]interface{}{
						"topics": vLog.Topics,
						"data":   vLog.Data,
					},
				}

				// Parse event based on topics
				// This is simplified - production would decode properly
				if len(vLog.Topics) > 0 {
					event.EventType = "transfer" // Simplified
				}

				eventHandler(event)
			}
		}
	}()

	return nil
}

// ValidateAddress validates an EVM address
func (e *EVMAdapter) ValidateAddress(address string) bool {
	return common.IsHexAddress(address)
}
