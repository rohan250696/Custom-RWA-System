package oracles

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// PriceOracle defines the interface for price oracles
type PriceOracle interface {
	GetPrice(assetID string) (float64, error)
	GetPriceHistory(assetID string, from, to time.Time) ([]PricePoint, error)
}

// PricePoint represents a price at a specific time
type PricePoint struct {
	Timestamp time.Time
	Price     float64
}

// ChainlinkOracle implements PriceOracle using Chainlink
type ChainlinkOracle struct {
	apiKey  string
	baseURL string
	client  *http.Client
}

// NewChainlinkOracle creates a new Chainlink oracle
func NewChainlinkOracle(apiKey string) *ChainlinkOracle {
	return &ChainlinkOracle{
		apiKey:  apiKey,
		baseURL: "https://api.chain.link",
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetPrice retrieves the current price for an asset
func (o *ChainlinkOracle) GetPrice(assetID string) (float64, error) {
	// In production, this would call actual Chainlink API
	// This is a simplified mock implementation
	
	url := fmt.Sprintf("%s/v1/price/%s", o.baseURL, assetID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", o.apiKey))
	req.Header.Set("Content-Type", "application/json")

	resp, err := o.client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch price: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Price float64 `json:"price"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return 0, fmt.Errorf("failed to parse response: %w", err)
	}

	return result.Price, nil
}

// GetPriceHistory retrieves price history for an asset
func (o *ChainlinkOracle) GetPriceHistory(assetID string, from, to time.Time) ([]PricePoint, error) {
	// Implementation would fetch historical data from Chainlink
	return nil, fmt.Errorf("not implemented")
}

// CustomOracle implements PriceOracle using custom HTTP feeds
type CustomOracle struct {
	feedURL string
	apiKey  string
	client  *http.Client
}

// NewCustomOracle creates a new custom oracle
func NewCustomOracle(feedURL, apiKey string) *CustomOracle {
	return &CustomOracle{
		feedURL: feedURL,
		apiKey:  apiKey,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetPrice retrieves the current price from custom feed
func (o *CustomOracle) GetPrice(assetID string) (float64, error) {
	url := fmt.Sprintf("%s/price/%s", o.feedURL, assetID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	if o.apiKey != "" {
		req.Header.Set("X-API-Key", o.apiKey)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := o.client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch price: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		AssetID string  `json:"asset_id"`
		Price   float64 `json:"price"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return 0, fmt.Errorf("failed to parse response: %w", err)
	}

	return result.Price, nil
}

// GetPriceHistory retrieves price history from custom feed
func (o *CustomOracle) GetPriceHistory(assetID string, from, to time.Time) ([]PricePoint, error) {
	url := fmt.Sprintf("%s/history/%s?from=%d&to=%d", 
		o.feedURL, assetID, from.Unix(), to.Unix())
	
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	if o.apiKey != "" {
		req.Header.Set("X-API-Key", o.apiKey)
	}

	resp, err := o.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch history: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Data []struct {
			Timestamp int64   `json:"timestamp"`
			Price     float64 `json:"price"`
		} `json:"data"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	pricePoints := make([]PricePoint, len(result.Data))
	for i, d := range result.Data {
		pricePoints[i] = PricePoint{
			Timestamp: time.Unix(d.Timestamp, 0),
			Price:     d.Price,
		}
	}

	return pricePoints, nil
}

// OracleFactory creates price oracles
type OracleFactory struct {
	chainlinkAPIKey string
	customFeedURL   string
	customAPIKey    string
}

// NewOracleFactory creates a new oracle factory
func NewOracleFactory(chainlinkAPIKey, customFeedURL, customAPIKey string) *OracleFactory {
	return &OracleFactory{
		chainlinkAPIKey: chainlinkAPIKey,
		customFeedURL:   customFeedURL,
		customAPIKey:    customAPIKey,
	}
}

// CreateOracle creates a price oracle
func (f *OracleFactory) CreateOracle(oracleType string) (PriceOracle, error) {
	switch oracleType {
	case "chainlink":
		return NewChainlinkOracle(f.chainlinkAPIKey), nil
	case "custom":
		return NewCustomOracle(f.customFeedURL, f.customAPIKey), nil
	default:
		return nil, fmt.Errorf("unsupported oracle type: %s", oracleType)
	}
}
