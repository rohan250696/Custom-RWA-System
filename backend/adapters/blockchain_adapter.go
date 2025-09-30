package adapters

import (
	"time"
)

// BlockchainAdapter defines the interface for blockchain interactions
// This abstraction allows the system to be chain-agnostic
type BlockchainAdapter interface {
	// Chain returns the name of the blockchain
	Chain() string

	// DeployToken deploys a new token contract
	DeployToken(name, symbol string, totalSupply int64, decimals int) (string, error)

	// MintToken mints new tokens to an address
	MintToken(tokenAddress, to string, amount int64) (string, error)

	// BurnToken burns tokens from an address
	BurnToken(tokenAddress, from string, amount int64) (string, error)

	// TransferToken transfers tokens between addresses
	TransferToken(tokenAddress, from, to string, amount int64) (string, error)

	// GetBalance retrieves the balance of an address
	GetBalance(tokenAddress, address string) (int64, error)

	// GetTransaction retrieves transaction details
	GetTransaction(txHash string) (*TransactionDetails, error)

	// ListenEvents starts listening to blockchain events
	ListenEvents(tokenAddress string, eventHandler func(Event)) error

	// ValidateAddress validates a blockchain address
	ValidateAddress(address string) bool
}

// Event represents a normalized blockchain event
type Event struct {
	Chain           string
	EventType       string // mint, burn, transfer, approval
	ContractAddress string
	TxHash          string
	BlockNumber     int64
	From            string
	To              string
	Amount          int64
	Timestamp       time.Time
	RawData         map[string]interface{}
}

// TransactionDetails contains detailed transaction information
type TransactionDetails struct {
	TxHash      string
	From        string
	To          string
	Value       int64
	Status      string // pending, confirmed, failed
	BlockNumber int64
	GasUsed     int64
	Timestamp   time.Time
}

// DeploymentResult contains information about a deployed contract
type DeploymentResult struct {
	ContractAddress string
	TxHash          string
	BlockNumber     int64
}

// AdapterFactory creates blockchain adapters
type AdapterFactory interface {
	CreateAdapter(chain string) (BlockchainAdapter, error)
}
