package events

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/rohanranjan/custom-rwa-system/adapters"
	"github.com/rohanranjan/custom-rwa-system/models"
)

// EventProcessor processes blockchain events
type EventProcessor struct {
	db EventDatabaseInterface
}

// EventDatabaseInterface defines event database operations
type EventDatabaseInterface interface {
	CreateBlockchainEvent(event *models.BlockchainEvent) error
	GetBlockchainEvent(id string) (*models.BlockchainEvent, error)
	UpdateTransaction(tx *models.Transaction) error
	GetTransactionByHash(txHash string) (*models.Transaction, error)
}

// NewEventProcessor creates a new event processor
func NewEventProcessor(db EventDatabaseInterface) *EventProcessor {
	return &EventProcessor{
		db: db,
	}
}

// ProcessEvent processes a blockchain event
func (ep *EventProcessor) ProcessEvent(event *adapters.Event) error {
	log.Printf("Processing event: type=%s, chain=%s, txHash=%s", event.EventType, event.Chain, event.TxHash)

	// Store event in database
	rawData, err := json.Marshal(event.RawData)
	if err != nil {
		return fmt.Errorf("failed to marshal event data: %w", err)
	}

	blockchainEvent := &models.BlockchainEvent{
		ID:              uuid.New().String(),
		Chain:           event.Chain,
		EventType:       event.EventType,
		ContractAddress: event.ContractAddress,
		TxHash:          event.TxHash,
		BlockNumber:     event.BlockNumber,
		Data:            string(rawData),
		ProcessedAt:     time.Now(),
		CreatedAt:       time.Now(),
	}

	if err := ep.db.CreateBlockchainEvent(blockchainEvent); err != nil {
		return fmt.Errorf("failed to store event: %w", err)
	}

	// Update transaction status if it exists
	tx, err := ep.db.GetTransactionByHash(event.TxHash)
	if err == nil && tx != nil {
		tx.Status = "confirmed"
		tx.BlockNumber = event.BlockNumber
		tx.UpdatedAt = time.Now()
		
		if err := ep.db.UpdateTransaction(tx); err != nil {
			log.Printf("Failed to update transaction: %v", err)
		}
	}

	// Handle specific event types
	switch event.EventType {
	case "mint":
		ep.handleMintEvent(event)
	case "burn":
		ep.handleBurnEvent(event)
	case "transfer":
		ep.handleTransferEvent(event)
	default:
		log.Printf("Unknown event type: %s", event.EventType)
	}

	return nil
}

// handleMintEvent handles mint events
func (ep *EventProcessor) handleMintEvent(event *adapters.Event) {
	log.Printf("Mint event: to=%s, amount=%d", event.To, event.Amount)
	// Add custom logic for mint events
	// e.g., update balances, send notifications, etc.
}

// handleBurnEvent handles burn events
func (ep *EventProcessor) handleBurnEvent(event *adapters.Event) {
	log.Printf("Burn event: from=%s, amount=%d", event.From, event.Amount)
	// Add custom logic for burn events
}

// handleTransferEvent handles transfer events
func (ep *EventProcessor) handleTransferEvent(event *adapters.Event) {
	log.Printf("Transfer event: from=%s, to=%s, amount=%d", event.From, event.To, event.Amount)
	// Add custom logic for transfer events
}

// StartEventListener starts listening to blockchain events
func (ep *EventProcessor) StartEventListener(adapter adapters.BlockchainAdapter, tokenAddress string) error {
	log.Printf("Starting event listener for %s on %s", tokenAddress, adapter.Chain())

	return adapter.ListenEvents(tokenAddress, func(event adapters.Event) {
		if err := ep.ProcessEvent(&event); err != nil {
			log.Printf("Error processing event: %v", err)
		}
	})
}
