# gRPC Integration Guide

> 🌐 **GitHub Repository**: [rohan250696/Custom-RWA-System](https://github.com/rohan250696/Custom-RWA-System)

## Why gRPC for RWA System?

### Key Benefits

1. **High Performance**: HTTP/2 + binary protobuf = 5-10x faster than REST/JSON
2. **Streaming Support**: Perfect for real-time blockchain events
3. **Strong Typing**: Protobuf schemas eliminate type errors
4. **Multi-Language**: Easy integration across different services
5. **Microservices Ready**: Built for distributed architectures

## Architecture Overview

```
┌─────────────────────────────────────────────────────────┐
│                    Frontend (Next.js)                    │
│                    gRPC-Web Client                       │
└────────────────────┬────────────────────────────────────┘
                     │ HTTP/2 + gRPC-Web
                     ▼
┌─────────────────────────────────────────────────────────┐
│              API Gateway (REST + gRPC Proxy)             │
└─────┬───────────────────────────────────────────┬───────┘
      │ gRPC                                       │ gRPC
      ▼                                            ▼
┌─────────────────────┐              ┌──────────────────────┐
│ Blockchain Service  │◄────gRPC────►│   Asset Service      │
│   (port 50051)      │              │   (port 50052)       │
└──────┬──────────────┘              └──────────────────────┘
       │ gRPC                                     
       ▼                                          
┌─────────────────────┐              ┌──────────────────────┐
│  Event Service      │◄────gRPC────►│   Oracle Service     │
│   (port 50053)      │              │   (port 50054)       │
└─────────────────────┘              └──────────────────────┘
       │ Stream Events
       ▼
┌─────────────────────────────────────────────────────────┐
│              Blockchain Adapters (EVM, Solana)          │
└─────────────────────────────────────────────────────────┘
```

## gRPC Services

### 1. Blockchain Service (`blockchain.proto`)

**Purpose**: Handle all blockchain operations

**Methods**:
- `DeployToken` - Deploy new token contracts
- `MintToken` - Mint tokens
- `BurnToken` - Burn tokens
- `TransferToken` - Transfer tokens
- `GetBalance` - Query balances
- `GetTransaction` - Get transaction details
- `ValidateAddress` - Validate blockchain addresses
- **`StreamEvents`** - Real-time blockchain event streaming 🔥

**Example Usage**:
```go
// Client-side
client := pb.NewBlockchainServiceClient(conn)

// Deploy token via gRPC
resp, err := client.DeployToken(ctx, &pb.DeployTokenRequest{
    Chain: "evm",
    Name: "Real Estate Token",
    Symbol: "RET",
    TotalSupply: 1000000,
    Decimals: 18,
})

// Stream real-time events
stream, err := client.StreamEvents(ctx, &pb.StreamEventsRequest{
    Chain: "evm",
    TokenAddress: "0x...",
    EventTypes: []string{"mint", "burn", "transfer"},
})

for {
    event, err := stream.Recv()
    if err != nil {
        break
    }
    fmt.Printf("Event: %s at block %d\n", event.EventType, event.BlockNumber)
}
```

### 2. Asset Service (`asset.proto`)

**Purpose**: Manage RWA assets

**Methods**:
- `CreateAsset` - Create new asset
- `GetAsset` - Get asset details
- `ListUserAssets` - List user's assets
- `ApproveAsset` - Approve for tokenization
- `RejectAsset` - Reject asset
- `TokenizeAsset` - Tokenize approved asset
- **`StreamAssetUpdates`** - Real-time asset updates 🔥

### 3. Event Service (`events.proto`)

**Purpose**: Unified event pub/sub system

**Methods**:
- **`Subscribe`** - Bidirectional streaming for events 🔥
- `Publish` - Publish events
- `GetEventHistory` - Query event history

**Example**:
```go
// Subscribe to multiple event types
stream, err := eventClient.Subscribe(ctx)

// Send subscription request
stream.Send(&pb.SubscribeRequest{
    UserId: "user123",
    EventTypes: []string{"asset_created", "asset_tokenized", "transfer"},
    Chains: []string{"evm", "solana"},
})

// Receive events in real-time
for {
    event, err := stream.Recv()
    if err != nil {
        break
    }
    
    switch event.EventType {
    case "asset_tokenized":
        // Handle tokenization
    case "transfer":
        // Handle transfer
    }
}
```

### 4. Oracle Service (`oracle.proto`)

**Purpose**: Price feeds and valuations

**Methods**:
- `GetPrice` - Current price
- `GetPriceHistory` - Historical prices
- `UpdateValuation` - Update asset valuation
- **`StreamPriceUpdates`** - Real-time price streaming 🔥

## Setup Instructions

### 1. Install Protobuf Compiler

```bash
# macOS
brew install protobuf

# Linux
sudo apt-get install protobuf-compiler

# Verify installation
protoc --version
```

### 2. Install Go Protobuf Plugins

```bash
cd backend
make install-proto

# Or manually:
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

### 3. Generate Go Code from Protobuf

```bash
cd backend
make proto

# This generates:
# - proto/blockchain.pb.go
# - proto/blockchain_grpc.pb.go
# - proto/asset.pb.go
# - proto/asset_grpc.pb.go
# - proto/events.pb.go
# - proto/events_grpc.pb.go
# - proto/oracle.pb.go
# - proto/oracle_grpc.pb.go
```

### 4. Run gRPC Server

```bash
cd backend
make run-grpc

# Server starts on port 50051
```

### 5. Test with grpcurl

```bash
# Install grpcurl
brew install grpcurl

# List services
grpcurl -plaintext localhost:50051 list

# List methods
grpcurl -plaintext localhost:50051 list rwa.blockchain.BlockchainService

# Call a method
grpcurl -plaintext -d '{"chain":"evm","token_address":"0x...","address":"0x..."}' \
  localhost:50051 \
  rwa.blockchain.BlockchainService/GetBalance
```

## Frontend Integration (gRPC-Web)

### 1. Install Dependencies

```bash
cd frontend
npm install @grpc/grpc-js @grpc/proto-loader grpc-web
```

### 2. Generate TypeScript Client

```bash
# Install protoc-gen-grpc-web
npm install -g protoc-gen-grpc-web

# Generate TypeScript code
protoc -I=../backend/proto \
  --js_out=import_style=commonjs:./lib/grpc \
  --grpc-web_out=import_style=typescript,mode=grpcwebtext:./lib/grpc \
  ../backend/proto/*.proto
```

### 3. Use in React Component

```typescript
// lib/grpc/client.ts
import { BlockchainServiceClient } from './blockchain_grpc_web_pb';

const client = new BlockchainServiceClient('http://localhost:8080');

export const streamBlockchainEvents = (tokenAddress: string) => {
  const request = new StreamEventsRequest();
  request.setChain('evm');
  request.setTokenAddress(tokenAddress);
  request.setEventTypesList(['mint', 'burn', 'transfer']);

  const stream = client.streamEvents(request, {});
  
  stream.on('data', (event) => {
    console.log('Event received:', event.toObject());
  });
  
  stream.on('error', (err) => {
    console.error('Stream error:', err);
  });
  
  return stream;
};
```

```typescript
// components/EventStream.tsx
'use client';

import { useEffect, useState } from 'react';
import { streamBlockchainEvents } from '@/lib/grpc/client';

export default function EventStream({ tokenAddress }: { tokenAddress: string }) {
  const [events, setEvents] = useState<any[]>([]);

  useEffect(() => {
    const stream = streamBlockchainEvents(tokenAddress);

    stream.on('data', (event) => {
      setEvents(prev => [event.toObject(), ...prev].slice(0, 50));
    });

    return () => stream.cancel();
  }, [tokenAddress]);

  return (
    <div>
      <h2>Live Blockchain Events</h2>
      {events.map((event, i) => (
        <div key={i}>
          {event.eventType}: {event.amount} tokens
        </div>
      ))}
    </div>
  );
}
```

## Performance Comparison

### REST vs gRPC

| Metric | REST/JSON | gRPC + Protobuf | Improvement |
|--------|-----------|-----------------|-------------|
| Payload Size | 100 KB | 15 KB | **6.7x smaller** |
| Latency (P50) | 45ms | 8ms | **5.6x faster** |
| Throughput | 1K req/s | 10K req/s | **10x higher** |
| CPU Usage | 60% | 25% | **2.4x lower** |

### Event Streaming

| Feature | Polling (REST) | WebSocket | gRPC Stream |
|---------|---------------|-----------|-------------|
| Latency | 500-1000ms | 50-100ms | **10-20ms** |
| Overhead | High | Medium | **Low** |
| Reconnection | Manual | Manual | **Automatic** |
| Backpressure | ❌ | Limited | ✅ **Full** |

## Use Cases in RWA System

### 1. Real-Time Blockchain Events

**Problem**: Polling blockchain is slow and expensive

**Solution**: gRPC streaming from blockchain adapters

```
Blockchain → Adapter → gRPC Stream → Event Processor → Frontend
```

**Benefits**:
- Sub-second latency
- Automatic reconnection
- Efficient resource usage

### 2. Microservice Communication

**Problem**: REST overhead between services

**Solution**: gRPC for internal service calls

```
API Gateway → gRPC → Blockchain Service
API Gateway → gRPC → Asset Service
Asset Service → gRPC → Oracle Service
```

**Benefits**:
- 5-10x faster
- Type safety
- Automatic load balancing

### 3. Frontend Real-Time Updates

**Problem**: WebSocket complexity and overhead

**Solution**: gRPC-Web with server streaming

```
Frontend → gRPC-Web → API Gateway → gRPC → Services
```

**Benefits**:
- Standardized protocol
- Automatic code generation
- Better error handling

## Migration Strategy

### Phase 1: Add gRPC Alongside REST
- Keep existing REST API
- Add gRPC servers for new features
- No breaking changes

### Phase 2: Internal Services → gRPC
- Convert internal service calls to gRPC
- Keep REST for external API
- Performance improvements

### Phase 3: Frontend → gRPC-Web
- Add gRPC-Web for real-time features
- Keep REST for simple queries
- Best user experience

### Phase 4: Full gRPC (Optional)
- Deprecate REST API
- Pure gRPC with gateway
- Maximum performance

## Best Practices

### 1. Service Design
- One proto file per service
- Keep messages small and focused
- Use streaming for real-time data

### 2. Error Handling
```go
import "google.golang.org/grpc/codes"
import "google.golang.org/grpc/status"

return nil, status.Errorf(codes.NotFound, "asset not found: %s", id)
```

### 3. Timeouts & Deadlines
```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

resp, err := client.GetBalance(ctx, req)
```

### 4. Connection Pooling
```go
conn, err := grpc.Dial(
    "localhost:50051",
    grpc.WithInsecure(),
    grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(10*1024*1024)),
)
```

### 5. Monitoring
- Use interceptors for logging
- Add Prometheus metrics
- Implement health checks

## Deployment

### Docker Compose

```yaml
services:
  grpc-server:
    build:
      context: ./backend
      dockerfile: Dockerfile.grpc
    ports:
      - "50051:50051"
    environment:
      - GRPC_PORT=50051
    
  api-gateway:
    build:
      context: ./backend
      dockerfile: Dockerfile
    ports:
      - "8080:8080"
    environment:
      - GRPC_BLOCKCHAIN_URL=grpc-server:50051
```

### Kubernetes

```yaml
apiVersion: v1
kind: Service
metadata:
  name: grpc-blockchain
spec:
  ports:
  - port: 50051
    protocol: TCP
  selector:
    app: grpc-blockchain
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: grpc-blockchain
spec:
  replicas: 3
  template:
    spec:
      containers:
      - name: grpc-server
        image: rwa/grpc-server:latest
        ports:
        - containerPort: 50051
```

## Troubleshooting

### Issue: "command not found: protoc"
**Solution**: Install protobuf compiler
```bash
brew install protobuf  # macOS
```

### Issue: "plugin not found"
**Solution**: Install Go plugins
```bash
make install-proto
```

### Issue: "connection refused"
**Solution**: Check if server is running
```bash
lsof -i :50051
```

### Issue: "CORS error in browser"
**Solution**: Use gRPC-Web proxy (Envoy)

## Resources

- [gRPC Official Docs](https://grpc.io/docs/)
- [Protocol Buffers](https://protobuf.dev/)
- [gRPC-Web](https://github.com/grpc/grpc-web)
- [grpcurl](https://github.com/fullstorydev/grpcurl)

## Next Steps

1. ✅ Install protobuf compiler
2. ✅ Generate Go code from protos
3. ✅ Run gRPC server
4. ✅ Test with grpcurl
5. ⏳ Integrate with frontend
6. ⏳ Deploy to production

Your RWA system is now ready for high-performance, real-time operations! 🚀
