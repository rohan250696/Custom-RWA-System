# RWA System Architecture

> 🌐 **GitHub Repository**: [rohan250696/Custom-RWA-System](https://github.com/rohan250696/Custom-RWA-System)

## Overview

The RWA (Real-World Assets) System is an **enterprise-grade platform** for tokenizing real-world assets across **unlimited blockchain networks**. The system features:

- ⚡ **High-Performance gRPC** architecture (5-10x faster than REST)
- 🌐 **Multi-Chain Support** (6+ EVM chains + Solana + unlimited custom chains)
- 📡 **Real-Time Event Streaming** (sub-second latency)
- 🔒 **Enterprise Security** (KYC/AML, RBAC, audit logs)
- 🚀 **Production-Ready** (Docker/K8s, horizontal scaling)

The system follows a **layered, chain-agnostic architecture** that completely separates business logic from blockchain-specific implementations using **gRPC microservices** and **adapter patterns**.

## Architecture Layers

### 1. Frontend Layer (React/Next.js)

**Technology Stack:**
- Next.js 14 (App Router)
- React 18
- TypeScript
- Wagmi (EVM wallet integration)
- Solana Wallet Adapter
- RainbowKit (wallet connection UI)
- TanStack Query (data fetching)
- Zustand (state management)
- Tailwind CSS (styling)

**Responsibilities:**
- User authentication and KYC/AML interface
- Asset tokenization request forms
- Token dashboard (balances, transactions)
- Trading, staking, or lending UI
- Real-time updates via WebSocket
- Multi-chain wallet connections (MetaMask, Phantom, etc.)

### 2. API Gateway / Auth Layer (Go)

**Technology Stack:**
- Go 1.21+
- Gin (HTTP framework)
- JWT (authentication)
- bcrypt (password hashing)

**Responsibilities:**
- JWT-based authentication
- Rate limiting (100 requests/minute)
- Request validation
- CORS handling
- Routing to core business logic
- API endpoint management

**Key Endpoints:**
```
POST   /api/v1/auth/register
POST   /api/v1/auth/login
GET    /api/v1/profile
PUT    /api/v1/profile

POST   /api/v1/assets
GET    /api/v1/assets/:id
GET    /api/v1/assets

POST   /api/v1/transactions/tokenize
POST   /api/v1/transactions/transfer
GET    /api/v1/transactions/balance
```

### 3. Core Business Logic Layer (Go)

**Components:**

#### Asset Manager
- Asset lifecycle management (creation, approval, tokenization)
- Off-chain validation
- Metadata management
- KYC/AML compliance checks

#### Transaction Orchestrator
- Coordinates blockchain operations
- Manages transaction lifecycle
- Monitors transaction status
- Updates database with blockchain events

**Design Patterns:**
- Dependency Injection (chain-agnostic design)
- Event-driven architecture (goroutines & channels)
- Interface-based abstractions

### 4. Blockchain Adapter Layer (Go)

**Interface Definition:**
```go
type BlockchainAdapter interface {
    Chain() string
    DeployToken(name, symbol string, totalSupply int64, decimals int) (string, error)
    MintToken(tokenAddress, to string, amount int64) (string, error)
    BurnToken(tokenAddress, from string, amount int64) (string, error)
    TransferToken(tokenAddress, from, to string, amount int64) (string, error)
    GetBalance(tokenAddress, address string) (int64, error)
    GetTransaction(txHash string) (*TransactionDetails, error)
    ListenEvents(tokenAddress string, eventHandler func(Event)) error
    ValidateAddress(address string) bool
}
```

**Implementations:**

1. **EVM Adapter** (`evm_adapter.go`)
   - Uses `go-ethereum` library
   - Supports Ethereum, Polygon, BSC, etc.
   - ERC-20 token standard
   - Event subscription via WebSocket

2. **Solana Adapter** (`solana_adapter.go`)
   - Uses `solana-go-sdk`
   - SPL token standard
   - Account polling for events

3. **Cosmos Adapter** (planned)
   - Tendermint RPC
   - IBC token standard

**Adapter Factory:**
Creates appropriate adapter based on chain name, enabling runtime chain selection.

### 5. Smart Contracts

#### EVM Contracts (Solidity)

**RWAToken.sol** (ERC-20)
- Mintable & Burnable
- Pausable (emergency stop)
- Role-based access control (Admin, Minter, Pauser)
- Asset metadata (type, ID, valuation)
- Dynamic token pricing based on valuation

**RWANFT.sol** (ERC-721)
- Unique asset representation
- Asset metadata per token
- Burnable
- URI storage for off-chain data

**Features:**
- OpenZeppelin contracts for security
- Upgradeable patterns (optional)
- Gas-optimized
- Comprehensive test coverage

### 6. Event Processing Layer

**Event Processor:**
- Listens to blockchain events
- Normalizes events across chains
- Updates database
- Triggers notifications
- Processes mint, burn, and transfer events

**Event Flow:**
```
Blockchain Event → Adapter → Event Processor → Database → WebSocket → Frontend
```

### 7. Oracle Integration

**Price Oracle Interface:**
```go
type PriceOracle interface {
    GetPrice(assetID string) (float64, error)
    GetPriceHistory(assetID string, from, to time.Time) ([]PricePoint, error)
}
```

**Implementations:**
- Chainlink Oracle (for EVM chains)
- Custom HTTP/gRPC feeds
- Aggregated price data

**Use Cases:**
- Asset valuation updates
- Token price calculation
- Compliance reporting

### 8. Database / Storage Layer

#### PostgreSQL (Relational Data)
**Tables:**
- `users` - User accounts and KYC status
- `assets` - Real-world asset records
- `tokenized_assets` - On-chain token information
- `transactions` - Transaction history
- `blockchain_events` - Event logs
- `kyc_records` - KYC/AML documents
- `audit_logs` - Security audit trail

#### MongoDB (Document Storage)
- Asset metadata and documents
- Off-chain proof storage
- Historical data archives

#### Redis (Caching)
- Session storage
- Rate limiting counters
- Real-time data caching

## Security Architecture

### Key Management
- **AWS KMS** integration for production
- **HashiCorp Vault** for secrets
- HD wallet support for institutional use
- User-signed transactions (MetaMask, Phantom)

### Authentication & Authorization
- JWT tokens with expiration
- Role-based access control (RBAC)
- KYC/AML verification
- IP whitelisting (optional)

### Smart Contract Security
- OpenZeppelin audited contracts
- Pausable mechanisms
- Multi-sig support (optional)
- Upgradeable patterns

## Scalability Features

### Backend
- Goroutines for concurrent processing
- Channel-based event handling
- Connection pooling (DB)
- Horizontal scaling support

### Database
- Read replicas for PostgreSQL
- MongoDB sharding
- Redis clustering

### Blockchain
- Batch transaction processing
- Gas optimization strategies
- Multiple RPC endpoints

## Deployment Architecture

### Development
```
Local Machine
├── Backend (Go) - :8080
├── Frontend (Next.js) - :3000
├── PostgreSQL - :5432
├── MongoDB - :27017
└── Redis - :6379
```

### Production
```
Load Balancer
├── Backend Instances (Auto-scaled)
│   ├── API Gateway
│   └── Core Services
├── Frontend (CDN)
├── Database Cluster
│   ├── PostgreSQL (Primary + Replicas)
│   ├── MongoDB (Replica Set)
│   └── Redis (Cluster)
└── Blockchain Nodes
    ├── EVM RPC
    ├── Solana RPC
    └── Cosmos RPC
```

## Data Flow Examples

### Asset Tokenization Flow
```
1. User creates asset via Frontend
2. Frontend → API Gateway (JWT auth)
3. API Gateway → Asset Manager
4. Asset Manager validates & stores in DB
5. Admin approves asset
6. User initiates tokenization
7. Transaction Orchestrator → Blockchain Adapter
8. Adapter deploys token contract
9. Adapter mints initial supply
10. Event Processor updates DB
11. WebSocket notifies Frontend
12. Frontend displays updated status
```

### Token Transfer Flow
```
1. User initiates transfer via Frontend
2. Frontend → API Gateway
3. Transaction Orchestrator → Blockchain Adapter
4. Adapter signs & sends transaction
5. Blockchain confirms transaction
6. Event Processor receives event
7. DB updated with new balances
8. WebSocket notifies users
```

## Key Design Principles

1. **Chain-Agnostic**: Core logic never depends on specific blockchains
2. **Event-Driven**: Asynchronous processing via events
3. **Scalable**: High concurrency with goroutines and channels
4. **Secure**: Centralized key management and auditing
5. **Extensible**: Adding new chains requires only new adapter
6. **Testable**: Interfaces enable easy mocking and testing

## Technology Rationale

- **Go for Backend**: Performance, concurrency, static typing
- **Next.js for Frontend**: SSR, routing, optimized React
- **PostgreSQL**: ACID compliance, complex queries
- **MongoDB**: Flexible schema for metadata
- **Redis**: Fast caching and session storage
- **Solidity**: Industry standard for EVM contracts
