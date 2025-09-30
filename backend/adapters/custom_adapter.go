package adapters

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

// CustomChainAdapter implements BlockchainAdapter for custom blockchains
// This adapter uses a generic JSON-RPC interface that can work with any blockchain
// that exposes a JSON-RPC or REST API
type CustomChainAdapter struct {
	chainID    string
	rpcURL     string
	apiKey     string
	httpClient *http.Client
	config     map[string]interface{}
}

// CustomChainConfig holds configuration for custom chains
type CustomChainConfig struct {
	ChainID        string
	RPCURL         string
	APIKey         string
	ExplorerURL    string
	NativeCurrency string
	Config         map[string]interface{}
}

// NewCustomChainAdapter creates a new custom chain adapter
func NewCustomChainAdapter(config CustomChainConfig) (*CustomChainAdapter, error) {
	if config.RPCURL == "" {
		return nil, errors.New("RPC URL is required")
	}

	return &CustomChainAdapter{
		chainID: config.ChainID,
		rpcURL:  config.RPCURL,
		apiKey:  config.APIKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		config: config.Config,
	}, nil
}

// Chain returns the chain identifier
func (c *CustomChainAdapter) Chain() string {
	return c.chainID
}

// DeployToken deploys a token on the custom chain
func (c *CustomChainAdapter) DeployToken(name, symbol string, totalSupply int64, decimals int) (string, error) {
	// Generic deployment via JSON-RPC
	payload := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "deploy_token",
		"params": map[string]interface{}{
			"name":         name,
			"symbol":       symbol,
			"totalSupply":  totalSupply,
			"decimals":     decimals,
		},
		"id": 1,
	}

	result, err := c.jsonRPCCall(payload)
	if err != nil {
		return "", fmt.Errorf("failed to deploy token: %w", err)
	}

	// Extract token address from result
	if tokenAddr, ok := result["tokenAddress"].(string); ok {
		return tokenAddr, nil
	}

	return "", errors.New("invalid response: missing tokenAddress")
}

// MintToken mints tokens on the custom chain
func (c *CustomChainAdapter) MintToken(tokenAddress, to string, amount int64) (string, error) {
	payload := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "mint_token",
		"params": map[string]interface{}{
			"tokenAddress": tokenAddress,
			"to":           to,
			"amount":       amount,
		},
		"id": 1,
	}

	result, err := c.jsonRPCCall(payload)
	if err != nil {
		return "", fmt.Errorf("failed to mint token: %w", err)
	}

	if txHash, ok := result["txHash"].(string); ok {
		return txHash, nil
	}

	return "", errors.New("invalid response: missing txHash")
}

// BurnToken burns tokens on the custom chain
func (c *CustomChainAdapter) BurnToken(tokenAddress, from string, amount int64) (string, error) {
	payload := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "burn_token",
		"params": map[string]interface{}{
			"tokenAddress": tokenAddress,
			"from":         from,
			"amount":       amount,
		},
		"id": 1,
	}

	result, err := c.jsonRPCCall(payload)
	if err != nil {
		return "", fmt.Errorf("failed to burn token: %w", err)
	}

	if txHash, ok := result["txHash"].(string); ok {
		return txHash, nil
	}

	return "", errors.New("invalid response: missing txHash")
}

// TransferToken transfers tokens on the custom chain
func (c *CustomChainAdapter) TransferToken(tokenAddress, from, to string, amount int64) (string, error) {
	payload := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "transfer_token",
		"params": map[string]interface{}{
			"tokenAddress": tokenAddress,
			"from":         from,
			"to":           to,
			"amount":       amount,
		},
		"id": 1,
	}

	result, err := c.jsonRPCCall(payload)
	if err != nil {
		return "", fmt.Errorf("failed to transfer token: %w", err)
	}

	if txHash, ok := result["txHash"].(string); ok {
		return txHash, nil
	}

	return "", errors.New("invalid response: missing txHash")
}

// GetBalance gets token balance on the custom chain
func (c *CustomChainAdapter) GetBalance(tokenAddress, address string) (int64, error) {
	payload := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "get_balance",
		"params": map[string]interface{}{
			"tokenAddress": tokenAddress,
			"address":      address,
		},
		"id": 1,
	}

	result, err := c.jsonRPCCall(payload)
	if err != nil {
		return 0, fmt.Errorf("failed to get balance: %w", err)
	}

	// Try different response formats
	if balance, ok := result["balance"].(float64); ok {
		return int64(balance), nil
	}
	if balance, ok := result["balance"].(int64); ok {
		return balance, nil
	}

	return 0, errors.New("invalid response: missing or invalid balance")
}

// GetTransaction gets transaction details
func (c *CustomChainAdapter) GetTransaction(txHash string) (*TransactionDetails, error) {
	payload := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "get_transaction",
		"params": map[string]interface{}{
			"txHash": txHash,
		},
		"id": 1,
	}

	result, err := c.jsonRPCCall(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}

	// Parse transaction details
	details := &TransactionDetails{
		TxHash: txHash,
	}

	if from, ok := result["from"].(string); ok {
		details.From = from
	}
	if to, ok := result["to"].(string); ok {
		details.To = to
	}
	if value, ok := result["value"].(float64); ok {
		details.Value = int64(value)
	}
	if status, ok := result["status"].(string); ok {
		details.Status = status
	}
	if blockNumber, ok := result["blockNumber"].(float64); ok {
		details.BlockNumber = int64(blockNumber)
	}

	return details, nil
}

// ListenEvents listens to blockchain events
func (c *CustomChainAdapter) ListenEvents(tokenAddress string, eventHandler func(Event)) error {
	// For custom chains, we can implement WebSocket or polling
	// This is a simplified polling implementation
	ctx := context.Background()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	var lastBlock int64 = 0

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			// Poll for new events
			payload := map[string]interface{}{
				"jsonrpc": "2.0",
				"method":  "get_events",
				"params": map[string]interface{}{
					"tokenAddress": tokenAddress,
					"fromBlock":    lastBlock,
				},
				"id": 1,
			}

			result, err := c.jsonRPCCall(payload)
			if err != nil {
				continue
			}

			// Parse events
			if events, ok := result["events"].([]interface{}); ok {
				for _, e := range events {
					if eventMap, ok := e.(map[string]interface{}); ok {
						event := c.parseEvent(eventMap)
						if event.BlockNumber > lastBlock {
							lastBlock = event.BlockNumber
						}
						eventHandler(event)
					}
				}
			}
		}
	}
}

// ValidateAddress validates an address on the custom chain
func (c *CustomChainAdapter) ValidateAddress(address string) bool {
	payload := map[string]interface{}{
		"jsonrpc": "2.0",
		"method":  "validate_address",
		"params": map[string]interface{}{
			"address": address,
		},
		"id": 1,
	}

	result, err := c.jsonRPCCall(payload)
	if err != nil {
		return false
	}

	if isValid, ok := result["isValid"].(bool); ok {
		return isValid
	}

	return false
}

// jsonRPCCall makes a JSON-RPC call to the custom chain
func (c *CustomChainAdapter) jsonRPCCall(payload map[string]interface{}) (map[string]interface{}, error) {
	jsonData, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	req, err := http.NewRequest("POST", c.rpcURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.apiKey))
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var rpcResponse struct {
		Result map[string]interface{} `json:"result"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.Unmarshal(body, &rpcResponse); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if rpcResponse.Error != nil {
		return nil, fmt.Errorf("RPC error %d: %s", rpcResponse.Error.Code, rpcResponse.Error.Message)
	}

	return rpcResponse.Result, nil
}

// parseEvent converts a map to an Event struct
func (c *CustomChainAdapter) parseEvent(eventMap map[string]interface{}) Event {
	event := Event{
		Chain:   c.chainID,
		RawData: eventMap,
	}

	if eventType, ok := eventMap["eventType"].(string); ok {
		event.EventType = eventType
	}
	if txHash, ok := eventMap["txHash"].(string); ok {
		event.TxHash = txHash
	}
	if blockNumber, ok := eventMap["blockNumber"].(float64); ok {
		event.BlockNumber = int64(blockNumber)
	}
	if from, ok := eventMap["from"].(string); ok {
		event.From = from
	}
	if to, ok := eventMap["to"].(string); ok {
		event.To = to
	}
	if amount, ok := eventMap["amount"].(float64); ok {
		event.Amount = int64(amount)
	}
	if contractAddr, ok := eventMap["contractAddress"].(string); ok {
		event.ContractAddress = contractAddr
	}

	event.Timestamp = time.Now()

	return event
}

// Import missing package
import (
	"bytes"
)
