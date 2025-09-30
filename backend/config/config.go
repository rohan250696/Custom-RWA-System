package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all application configuration
type Config struct {
	Server     ServerConfig
	Database   DatabaseConfig
	MongoDB    MongoDBConfig
	Redis      RedisConfig
	JWT        JWTConfig
	Blockchain BlockchainConfig
	AWS        AWSConfig
	Oracle     OracleConfig
	CORS       CORSConfig
	RateLimit  RateLimitConfig
}

type ServerConfig struct {
	Port        string
	Environment string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type MongoDBConfig struct {
	URI      string
	Database string
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

type JWTConfig struct {
	Secret string
	Expiry time.Duration
}

type BlockchainConfig struct {
	EVM    EVMConfig
	Solana SolanaConfig
	Cosmos CosmosConfig
}

type EVMConfig struct {
	RPCURL     string
	ChainID    int64
	PrivateKey string
}

type SolanaConfig struct {
	RPCURL     string
	PrivateKey string
}

type CosmosConfig struct {
	RPCURL     string
	ChainID    string
	PrivateKey string
}

type AWSConfig struct {
	Region          string
	AccessKeyID     string
	SecretAccessKey string
	KMSKeyID        string
}

type OracleConfig struct {
	ChainlinkAddress string
	APIKey           string
}

type CORSConfig struct {
	AllowedOrigins []string
}

type RateLimitConfig struct {
	Requests int
	Duration time.Duration
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	// Load .env file if it exists
	godotenv.Load()

	jwtExpiry, err := time.ParseDuration(getEnv("JWT_EXPIRY", "24h"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_EXPIRY: %w", err)
	}

	rateLimitDuration, err := time.ParseDuration(getEnv("RATE_LIMIT_DURATION", "1m"))
	if err != nil {
		return nil, fmt.Errorf("invalid RATE_LIMIT_DURATION: %w", err)
	}

	config := &Config{
		Server: ServerConfig{
			Port:        getEnv("PORT", "8080"),
			Environment: getEnv("ENVIRONMENT", "development"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("POSTGRES_HOST", "localhost"),
			Port:     getEnv("POSTGRES_PORT", "5432"),
			User:     getEnv("POSTGRES_USER", "rwa_user"),
			Password: getEnv("POSTGRES_PASSWORD", "rwa_password"),
			DBName:   getEnv("POSTGRES_DB", "rwa_system"),
			SSLMode:  getEnv("POSTGRES_SSL_MODE", "disable"),
		},
		MongoDB: MongoDBConfig{
			URI:      getEnv("MONGO_URI", "mongodb://localhost:27017"),
			Database: getEnv("MONGO_DATABASE", "rwa_metadata"),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvAsInt("REDIS_DB", 0),
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET", "change-this-secret"),
			Expiry: jwtExpiry,
		},
		Blockchain: BlockchainConfig{
			EVM: EVMConfig{
				RPCURL:     getEnv("EVM_RPC_URL", ""),
				ChainID:    int64(getEnvAsInt("EVM_CHAIN_ID", 1)),
				PrivateKey: getEnv("EVM_PRIVATE_KEY", ""),
			},
			Solana: SolanaConfig{
				RPCURL:     getEnv("SOLANA_RPC_URL", "https://api.mainnet-beta.solana.com"),
				PrivateKey: getEnv("SOLANA_PRIVATE_KEY", ""),
			},
			Cosmos: CosmosConfig{
				RPCURL:     getEnv("COSMOS_RPC_URL", ""),
				ChainID:    getEnv("COSMOS_CHAIN_ID", "cosmoshub-4"),
				PrivateKey: getEnv("COSMOS_PRIVATE_KEY", ""),
			},
		},
		AWS: AWSConfig{
			Region:          getEnv("AWS_REGION", "us-east-1"),
			AccessKeyID:     getEnv("AWS_ACCESS_KEY_ID", ""),
			SecretAccessKey: getEnv("AWS_SECRET_ACCESS_KEY", ""),
			KMSKeyID:        getEnv("AWS_KMS_KEY_ID", ""),
		},
		Oracle: OracleConfig{
			ChainlinkAddress: getEnv("CHAINLINK_ORACLE_ADDRESS", ""),
			APIKey:           getEnv("ORACLE_API_KEY", ""),
		},
		CORS: CORSConfig{
			AllowedOrigins: []string{getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")},
		},
		RateLimit: RateLimitConfig{
			Requests: getEnvAsInt("RATE_LIMIT_REQUESTS", 100),
			Duration: rateLimitDuration,
		},
	}

	return config, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}

// GetDSN returns PostgreSQL connection string
func (c *DatabaseConfig) GetDSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Password, c.DBName, c.SSLMode)
}
