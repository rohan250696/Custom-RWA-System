# Multi-Chain & Custom Chain Integration Guide

> 🌐 **GitHub Repository**: [rohan250696/Custom-RWA-System](https://github.com/rohan250696/Custom-RWA-System)

## Overview

The RWA System supports **unlimited blockchain networks** including:
- ✅ **Standard EVM chains**: Ethereum, Polygon, BSC, Arbitrum, Optimism
- ✅ **Solana**
- ✅ **Cosmos** (coming soon)
- ✅ **Custom blockchains** - any chain with JSON-RPC or REST API

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│              Multi-Chain Coordinator (gRPC)                  │
│  - Manages multiple chain adapters                          │
│  - Aggregates cross-chain data                              │
│  - Streams events from all chains                           │
└────────┬────────────────────────────────────────────────────┘
         │
         ├─► EVM Adapter (Ethereum, Polygon, BSC, etc.)
         ├─► Solana Adapter
         ├─► Cosmos Adapter
         ├─► Custom Chain Adapter 1 (Your Blockchain)
         ├─► Custom Chain Adapter 2 (Partner Chain)
         └─► Custom Chain Adapter N (...)
```

## Custom Chain Integration

### 1. JSON-RPC Interface

Your custom blockchain needs to implement these JSON-RPC methods:

```json
// Deploy Token
{
  "jsonrpc": "2.0",
  "method": "deploy_token",
  "params": {
    "name": "My Token",
    "symbol": "MTK",
    "totalSupply": 1000000,
    "decimals": 18
  },
  "id": 1
}

// Response
{
  "jsonrpc": "2.0",
  "result": {
    "tokenAddress": "0x..."
  },
  "id": 1
}

// Mint Token
{
  "jsonrpc": "2.0",
  "method": "mint_token",
  "params": {
    "tokenAddress": "0x...",
    "to": "0x...",
    "amount": 1000
  },
  "id": 1
}

// Get Balance
{
  "jsonrpc": "2.0",
  "method": "get_balance",
  "params": {
    "tokenAddress": "0x...",
    "address": "0x..."
  },
  "id": 1
}

// Get Events
{
  "jsonrpc": "2.0",
  "method": "get_events",
  "params": {
    "tokenAddress": "0x...",
    "fromBlock": 12345
  },
  "id": 1
}
```

### 2. Register Custom Chain

```go
// Via gRPC
client := pb.NewBlockchainServiceClient(conn)

resp, err := client.RegisterCustomChain(ctx, &pb.RegisterCustomChainRequest{
    ChainId: "my-custom-chain",
    RpcEndpoint: "https://rpc.mychain.com",
    ChainInfo: &pb.ChainInfo{
        ChainName: "My Custom Blockchain",
        ChainType: pb.ChainType_CHAIN_TYPE_CUSTOM,
        NativeCurrency: "MCC",
        ExplorerUrl: "https://explorer.mychain.com",
        SupportsSmartContracts: true,
        SupportedStandards: []string{"custom-token-standard"},
    },
    AdapterConfig: map[string]string{
        "api_key": "your-api-key",
        "network": "mainnet",
    },
})
```

```bash
# Via grpcurl
grpcurl -plaintext -d '{
  "chain_id": "my-custom-chain",
  "rpc_endpoint": "https://rpc.mychain.com",
  "chain_info": {
    "chain_name": "My Custom Blockchain",
    "chain_type": 4,
    "native_currency": "MCC",
    "explorer_url": "https://explorer.mychain.com"
  }
}' localhost:50051 rwa.blockchain.BlockchainService/RegisterCustomChain
```

### 3. Use Custom Chain

Once registered, use it like any other chain:

```go
// Deploy token on custom chain
client.DeployToken(ctx, &pb.DeployTokenRequest{
    Chain: "my-custom-chain",
    ChainType: pb.ChainType_CHAIN_TYPE_CUSTOM,
    Name: "Custom Token",
    Symbol: "CTK",
    TotalSupply: 1000000,
    Decimals: 18,
})

// Get balance
client.GetBalance(ctx, &pb.GetBalanceRequest{
    Chain: "my-custom-chain",
    TokenAddress: "0x...",
    Address: "0x...",
})
```

## Multi-Chain Operations

### 1. Query Balances Across All Chains

```go
// Get token balance across multiple chains
resp, err := client.GetMultiChainBalance(ctx, &pb.GetMultiChainBalanceRequest{
    Address: "0x...",
    TokenSymbol: "RWA",
    ChainIds: []string{
        "ethereum",
        "polygon",
        "bsc",
        "my-custom-chain",
    },
})

for _, balance := range resp.Balances {
    fmt.Printf("%s: %d tokens (%.2f USD)\n", 
        balance.ChainId, 
        balance.Balance, 
        balance.ValueUsd)
}
```

### 2. Stream Events from Multiple Chains

```go
// Stream events from all chains
stream, err := client.StreamMultiChainEvents(ctx, &pb.StreamMultiChainEventsRequest{
    ChainIds: []string{
        "ethereum",
        "polygon",
        "solana",
        "my-custom-chain",
    },
    EventTypes: []string{"mint", "burn", "transfer"},
    UserAddress: "0x...",  // Optional: filter by user
})

for {
    event, err := stream.Recv()
    if err != nil {
        break
    }
    
    fmt.Printf("[%s] %s: %d tokens from %s to %s (tx: %s)\n",
        event.Chain,
        event.EventType,
        event.Amount,
        event.FromAddress,
        event.ToAddress,
        event.TxHash)
}
```

### 3. List Supported Chains

```go
resp, err := client.GetSupportedChains(ctx, &pb.GetSupportedChainsRequest{})

for _, chain := range resp.Chains {
    fmt.Printf("Chain: %s (%s)\n", chain.ChainName, chain.ChainId)
    fmt.Printf("  Type: %s\n", chain.ChainType)
    fmt.Printf("  RPC: %s\n", chain.RpcUrl)
    fmt.Printf("  Standards: %v\n", chain.SupportedStandards)
}
```

## Frontend Integration (Multi-Chain Dashboard)

### React Component Example

```typescript
'use client';

import { useEffect, useState } from 'react';
import { streamMultiChainEvents } from '@/lib/grpc/blockchain-client';

interface ChainBalance {
  chainId: string;
  balance: number;
  valueUsd: number;
}

export default function MultiChainDashboard({ address }: { address: string }) {
  const [balances, setBalances] = useState<ChainBalance[]>([]);
  const [events, setEvents] = useState<any[]>([]);

  useEffect(() => {
    // Fetch balances from multiple chains
    const fetchBalances = async () => {
      const response = await getMultiChainBalance({
        address,
        chainIds: ['ethereum', 'polygon', 'bsc', 'solana'],
      });
      setBalances(response.balances);
    };

    // Stream events from all chains
    const stream = streamMultiChainEvents({
      chainIds: ['ethereum', 'polygon', 'bsc', 'solana'],
      userAddress: address,
    });

    stream.on('data', (event) => {
      setEvents(prev => [event, ...prev].slice(0, 50));
    });

    fetchBalances();

    return () => stream.cancel();
  }, [address]);

  return (
    <div className="multi-chain-dashboard">
      <h2>Your Assets Across All Chains</h2>
      
      {/* Aggregate Balance */}
      <div className="total-balance">
        <h3>Total Value</h3>
        <p>${balances.reduce((sum, b) => sum + b.valueUsd, 0).toFixed(2)}</p>
      </div>

      {/* Per-Chain Balances */}
      <div className="chain-balances">
        {balances.map(balance => (
          <div key={balance.chainId} className="chain-card">
            <h4>{balance.chainId}</h4>
            <p>{balance.balance} tokens</p>
            <p>${balance.valueUsd.toFixed(2)}</p>
          </div>
        ))}
      </div>

      {/* Live Events */}
      <div className="live-events">
        <h3>Live Transactions (All Chains)</h3>
        {events.map((event, i) => (
          <div key={i} className="event-item">
            <span className="chain-badge">{event.chain}</span>
            <span>{event.eventType}</span>
            <span>{event.amount} tokens</span>
            <a href={`${event.explorerUrl}/tx/${event.txHash}`}>
              View →
            </a>
          </div>
        ))}
      </div>
    </div>
  );
}
```

## Custom Chain Example: Private Blockchain

### Scenario: Company Internal Blockchain

```go
// Register your company's private blockchain
client.RegisterCustomChain(ctx, &pb.RegisterCustomChainRequest{
    ChainId: "acme-corp-chain",
    RpcEndpoint: "https://blockchain.acme.com/rpc",
    ChainInfo: &pb.ChainInfo{
        ChainName: "ACME Corporation Chain",
        ChainType: pb.ChainType_CHAIN_TYPE_CUSTOM,
        NativeCurrency: "ACME",
        ExplorerUrl: "https://explorer.acme.com",
        IsTestnet: false,
        SupportsSmartContracts: true,
        SupportedStandards: []string{"ACME-TOKEN-v1"},
        CustomConfig: map[string]string{
            "consensus": "proof-of-authority",
            "tps": "10000",
            "finality": "instant",
        },
    },
    AdapterConfig: map[string]string{
        "api_key": "acme-internal-key",
        "auth_method": "bearer",
        "network_id": "acme-mainnet",
    },
})

// Now tokenize assets on your private chain
resp, err := client.DeployToken(ctx, &pb.DeployTokenRequest{
    Chain: "acme-corp-chain",
    ChainType: pb.ChainType_CHAIN_TYPE_CUSTOM,
    Name: "ACME Real Estate Token",
    Symbol: "ACME-RE",
    TotalSupply: 1000000,
    Decimals: 18,
    CustomParams: map[string]string{
        "compliance": "sec-compliant",
        "transfer_restrictions": "kyc-required",
    },
})
```

## Supported Chains (Out of the Box)

### EVM Chains
- ✅ Ethereum Mainnet
- ✅ Polygon
- ✅ Binance Smart Chain
- ✅ Arbitrum
- ✅ Optimism
- ✅ Avalanche (add RPC URL)
- ✅ Fantom (add RPC URL)
- ✅ Any EVM-compatible chain

### Non-EVM Chains
- ✅ Solana
- ⏳ Cosmos SDK chains
- ✅ Custom blockchains (via JSON-RPC)

## Performance Benefits

### Traditional Approach (Sequential)
```
Query Ethereum → 200ms
Query Polygon  → 180ms
Query BSC      → 220ms
Total: 600ms
```

### Multi-Chain Coordinator (Parallel)
```
Query all chains concurrently → 220ms
Speedup: 2.7x faster
```

### Event Streaming
```
Traditional Polling: 500-1000ms latency
gRPC Streaming: 10-20ms latency
Improvement: 50x faster
```

## Configuration Examples

### Add Multiple EVM Networks

```go
// Avalanche
factory.RegisterCustomChain("avalanche", adapters.CustomChainConfig{
    ChainID: "avalanche",
    RPCURL: "https://api.avax.network/ext/bc/C/rpc",
    ExplorerURL: "https://snowtrace.io",
    NativeCurrency: "AVAX",
})

// Fantom
factory.RegisterCustomChain("fantom", adapters.CustomChainConfig{
    ChainID: "fantom",
    RPCURL: "https://rpc.ftm.tools",
    ExplorerURL: "https://ftmscan.com",
    NativeCurrency: "FTM",
})
```

### Environment Variables

```bash
# .env
EVM_RPC_URL=https://mainnet.infura.io/v3/YOUR_KEY
POLYGON_RPC_URL=https://polygon-rpc.com
BSC_RPC_URL=https://bsc-dataseed.binance.org
SOLANA_RPC_URL=https://api.mainnet-beta.solana.com

# Custom chains
CUSTOM_CHAIN_1_RPC=https://rpc.customchain1.com
CUSTOM_CHAIN_1_API_KEY=your-api-key
```

## API Reference

### gRPC Methods

```protobuf
// Register a custom blockchain
rpc RegisterCustomChain(RegisterCustomChainRequest) 
    returns (RegisterCustomChainResponse);

// Get all supported chains
rpc GetSupportedChains(GetSupportedChainsRequest) 
    returns (GetSupportedChainsResponse);

// Get info about a specific chain
rpc GetChainInfo(GetChainInfoRequest) 
    returns (GetChainInfoResponse);

// Query balances across multiple chains
rpc GetMultiChainBalance(GetMultiChainBalanceRequest) 
    returns (GetMultiChainBalanceResponse);

// Stream events from multiple chains
rpc StreamMultiChainEvents(StreamMultiChainEventsRequest) 
    returns (stream BlockchainEvent);
```

## Testing

```bash
# Register custom chain
grpcurl -plaintext -d '{
  "chain_id": "test-chain",
  "rpc_endpoint": "http://localhost:8545"
}' localhost:50051 rwa.blockchain.BlockchainService/RegisterCustomChain

# List supported chains
grpcurl -plaintext localhost:50051 \
  rwa.blockchain.BlockchainService/GetSupportedChains

# Get multi-chain balance
grpcurl -plaintext -d '{
  "address": "0x...",
  "chain_ids": ["ethereum", "polygon", "test-chain"]
}' localhost:50051 rwa.blockchain.BlockchainService/GetMultiChainBalance
```

## Next Steps

1. ✅ Register your custom blockchains
2. ✅ Deploy tokens across multiple chains
3. ✅ Build multi-chain dashboards
4. ✅ Stream real-time events from all chains
5. ✅ Aggregate cross-chain analytics

Your RWA system now supports **any blockchain**, making it truly chain-agnostic! 🌐🚀
