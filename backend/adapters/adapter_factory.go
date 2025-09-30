package adapters

import (
	"fmt"
	"sync"

	"github.com/rohanranjan/custom-rwa-system/config"
)

// DefaultAdapterFactory implements AdapterFactory with multi-chain support
type DefaultAdapterFactory struct {
	config         *config.Config
	customChains   map[string]CustomChainConfig
	customAdapters map[string]BlockchainAdapter
	mu             sync.RWMutex
}

// NewAdapterFactory creates a new adapter factory
func NewAdapterFactory(cfg *config.Config) *DefaultAdapterFactory {
	return &DefaultAdapterFactory{
		config:         cfg,
		customChains:   make(map[string]CustomChainConfig),
		customAdapters: make(map[string]BlockchainAdapter),
	}
}

// CreateAdapter creates a blockchain adapter based on the chain name
func (f *DefaultAdapterFactory) CreateAdapter(chain string) (BlockchainAdapter, error) {
	// Check for custom chains first
	f.mu.RLock()
	if adapter, exists := f.customAdapters[chain]; exists {
		f.mu.RUnlock()
		return adapter, nil
	}
	f.mu.RUnlock()

	// Standard chains
	switch chain {
	case "evm", "ethereum", "mainnet":
		return NewEVMAdapter(
			f.config.Blockchain.EVM.RPCURL,
			f.config.Blockchain.EVM.PrivateKey,
			f.config.Blockchain.EVM.ChainID,
		)
	case "polygon":
		return NewEVMAdapter(
			"https://polygon-rpc.com",
			f.config.Blockchain.EVM.PrivateKey,
			137, // Polygon chain ID
		)
	case "bsc", "binance":
		return NewEVMAdapter(
			"https://bsc-dataseed.binance.org",
			f.config.Blockchain.EVM.PrivateKey,
			56, // BSC chain ID
		)
	case "arbitrum":
		return NewEVMAdapter(
			"https://arb1.arbitrum.io/rpc",
			f.config.Blockchain.EVM.PrivateKey,
			42161, // Arbitrum One chain ID
		)
	case "optimism":
		return NewEVMAdapter(
			"https://mainnet.optimism.io",
			f.config.Blockchain.EVM.PrivateKey,
			10, // Optimism chain ID
		)
	case "solana":
		return NewSolanaAdapter(
			f.config.Blockchain.Solana.RPCURL,
			f.config.Blockchain.Solana.PrivateKey,
		)
	case "cosmos":
		// Cosmos adapter would be implemented similarly
		return nil, fmt.Errorf("cosmos adapter not yet implemented")
	default:
		// Check if it's a registered custom chain
		f.mu.RLock()
		customConfig, exists := f.customChains[chain]
		f.mu.RUnlock()
		
		if exists {
			adapter, err := NewCustomChainAdapter(customConfig)
			if err != nil {
				return nil, fmt.Errorf("failed to create custom adapter: %w", err)
			}
			
			// Cache the adapter
			f.mu.Lock()
			f.customAdapters[chain] = adapter
			f.mu.Unlock()
			
			return adapter, nil
		}
		
		return nil, fmt.Errorf("unsupported blockchain: %s", chain)
	}
}

// RegisterCustomChain registers a custom blockchain
func (f *DefaultAdapterFactory) RegisterCustomChain(chainID string, config CustomChainConfig) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	// Validate config
	if config.RPCURL == "" {
		return fmt.Errorf("RPC URL is required for custom chain")
	}

	config.ChainID = chainID
	f.customChains[chainID] = config

	// Create and cache adapter
	adapter, err := NewCustomChainAdapter(config)
	if err != nil {
		return fmt.Errorf("failed to create adapter: %w", err)
	}

	f.customAdapters[chainID] = adapter
	return nil
}

// GetSupportedChains returns list of supported blockchain networks
func (f *DefaultAdapterFactory) GetSupportedChains() []string {
	f.mu.RLock()
	defer f.mu.RUnlock()

	chains := []string{
		"evm", "ethereum", "polygon", "bsc", "arbitrum", "optimism",
		"solana",
		// "cosmos", // Coming soon
	}

	// Add custom chains
	for chainID := range f.customChains {
		chains = append(chains, chainID)
	}

	return chains
}

// GetChainInfo returns information about a chain
func (f *DefaultAdapterFactory) GetChainInfo(chainID string) (map[string]interface{}, error) {
	info := make(map[string]interface{})

	switch chainID {
	case "ethereum", "evm", "mainnet":
		info["chainId"] = "1"
		info["name"] = "Ethereum Mainnet"
		info["type"] = "evm"
		info["nativeCurrency"] = "ETH"
		info["rpcUrl"] = f.config.Blockchain.EVM.RPCURL
		info["explorer"] = "https://etherscan.io"
	case "polygon":
		info["chainId"] = "137"
		info["name"] = "Polygon"
		info["type"] = "evm"
		info["nativeCurrency"] = "MATIC"
		info["rpcUrl"] = "https://polygon-rpc.com"
		info["explorer"] = "https://polygonscan.com"
	case "bsc", "binance":
		info["chainId"] = "56"
		info["name"] = "BNB Smart Chain"
		info["type"] = "evm"
		info["nativeCurrency"] = "BNB"
		info["rpcUrl"] = "https://bsc-dataseed.binance.org"
		info["explorer"] = "https://bscscan.com"
	case "arbitrum":
		info["chainId"] = "42161"
		info["name"] = "Arbitrum One"
		info["type"] = "evm"
		info["nativeCurrency"] = "ETH"
		info["rpcUrl"] = "https://arb1.arbitrum.io/rpc"
		info["explorer"] = "https://arbiscan.io"
	case "optimism":
		info["chainId"] = "10"
		info["name"] = "Optimism"
		info["type"] = "evm"
		info["nativeCurrency"] = "ETH"
		info["rpcUrl"] = "https://mainnet.optimism.io"
		info["explorer"] = "https://optimistic.etherscan.io"
	case "solana":
		info["name"] = "Solana"
		info["type"] = "solana"
		info["nativeCurrency"] = "SOL"
		info["rpcUrl"] = f.config.Blockchain.Solana.RPCURL
		info["explorer"] = "https://explorer.solana.com"
	default:
		// Check custom chains
		f.mu.RLock()
		customConfig, exists := f.customChains[chainID]
		f.mu.RUnlock()

		if !exists {
			return nil, fmt.Errorf("chain not found: %s", chainID)
		}

		info["chainId"] = customConfig.ChainID
		info["name"] = customConfig.ChainID
		info["type"] = "custom"
		info["nativeCurrency"] = customConfig.NativeCurrency
		info["rpcUrl"] = customConfig.RPCURL
		info["explorer"] = customConfig.ExplorerURL
		info["config"] = customConfig.Config
	}

	return info, nil
}

// RemoveCustomChain removes a custom chain
func (f *DefaultAdapterFactory) RemoveCustomChain(chainID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	delete(f.customChains, chainID)
	delete(f.customAdapters, chainID)
	return nil
}
