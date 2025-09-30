# Quick Start Guide

> 🌐 **GitHub**: [rohan250696/Custom-RWA-System](https://github.com/rohan250696/Custom-RWA-System)

Get your **Multi-Chain RWA System** with **gRPC streaming** up and running in 5 minutes!

## Prerequisites

Install these tools:
- [Docker Desktop](https://www.docker.com/products/docker-desktop)
- [Make](https://www.gnu.org/software/make/) (usually pre-installed on Mac/Linux)

## Step 1: Clone & Start the System

```bash
# Clone the repository
git clone https://github.com/rohan250696/Custom-RWA-System.git
cd Custom-RWA-System

# Start all services with Docker Compose
make start
```

This will start:
- ✅ PostgreSQL database (port 5432)
- ✅ MongoDB database (port 27017)
- ✅ Redis cache (port 6379)
- ✅ Backend REST API server (Go, port 8080)
- ✅ Backend gRPC server (Go, port 50051)
- ✅ Frontend web app (Next.js, port 3000)

## Step 2: Access the Application

Open your browser:
- **Frontend**: http://localhost:3000
- **Backend API**: http://localhost:8080
- **API Health Check**: http://localhost:8080/health

## Step 3: Create an Account

1. Go to http://localhost:3000
2. Click "Register"
3. Fill in your details:
   - Email
   - Password (min 8 characters)
   - First & Last Name
4. Click "Register"

## Step 4: Create Your First Asset

1. Login with your credentials
2. Click "Create New Asset"
3. Fill in asset details:
   - Name: "Downtown Office Building"
   - Type: Real Estate
   - Valuation: $1,000,000
   - Currency: USD
   - Description: Add details
4. Click "Create Asset"

## Step 5: Tokenize the Asset

1. Go to "Tokenize" page
2. Select your asset
3. **Choose blockchain** from:
   - 🟠 Ethereum
   - 🟣 Polygon
   - 💛 BSC (Binance Smart Chain)
   - 🔷 Arbitrum
   - 🔴 Optimism
   - ◎ Solana
   - 🔗 Your custom chain
4. Set token details:
   - Name: "Downtown Office Token"
   - Symbol: "DOT"
   - Total Supply: 1000000
   - Decimals: 18
5. Connect your Web3 wallet (MetaMask for EVM, Phantom for Solana)
6. Click "Tokenize Asset"

## Step 6: View Multi-Chain Dashboard

1. Go to Dashboard
2. Click "🌐 Show Multi-Chain View"
3. See **real-time features**:
   - ✅ Multi-chain balance aggregation
   - ✅ Live blockchain events streaming
   - ✅ Total portfolio value in USD
   - ✅ Per-chain breakdown
4. Watch live events from all chains simultaneously!

## Useful Commands

```bash
# View all logs
make logs

# View backend logs only
make logs-backend

# View frontend logs only
make logs-frontend

# Stop all services
make stop

# Restart services
make restart

# Clean up (removes all data)
make clean

# Connect to database
make psql
```

## Development Mode

Want to modify code? Run services locally:

### Backend
```bash
cd backend
go mod download
go run cmd/api-gateway/main.go
```

### Frontend
```bash
cd frontend
npm install
npm run dev
```

### Smart Contracts
```bash
cd contracts/evm
npm install
npm run compile
npm test
```

## Troubleshooting

### Port Already in Use
```bash
# Stop the service using the port
make stop

# Or change the port in docker-compose.yml
```

### Docker Issues
```bash
# Restart Docker Desktop
# Then run
make clean
make start
```

### Database Connection Failed
```bash
# Check if databases are running
docker-compose ps

# Restart databases
docker-compose restart postgres mongodb redis
```

### Frontend Build Errors
```bash
cd frontend
rm -rf node_modules .next
npm install
```

## Next Steps

- Read [ARCHITECTURE.md](./ARCHITECTURE.md) to understand the system
- Read [DEPLOYMENT.md](./DEPLOYMENT.md) for production deployment
- Check [README.md](./README.md) for detailed documentation
- Deploy contracts: `cd contracts/evm && npm run deploy:testnet`

## Getting Help

- **Documentation**: Check the `/docs` folder
- **API Docs**: http://localhost:8080/swagger (when implemented)
- **Issues**: Create a GitHub issue
- **Logs**: `make logs` to see what's happening

## What's Next?

### Try Multi-Chain Features:
1. ✅ **Multi-Chain Balance**: View assets across all blockchains
2. ✅ **Live Event Stream**: Watch real-time mint/burn/transfer events
3. ✅ **Deploy to Multiple Chains**: Tokenize same asset on Ethereum + Polygon + BSC
4. ✅ **Custom Chain**: Register your private blockchain
5. ✅ **gRPC Streaming**: Sub-second latency for all updates

### Advanced Features:
6. ✅ **Cross-Chain Bridge**: Transfer tokens between chains
7. ✅ **KYC Compliance**: Batch verify users
8. ✅ **Oracle Integration**: Real-time asset valuations
9. ✅ **Role-Based Access**: Admin, Minter, Compliance roles
10. ✅ **Production Deployment**: Scale to Kubernetes

### Learn More:
- `GRPC_INTEGRATION.md` - High-performance gRPC setup
- `MULTI_CHAIN_GUIDE.md` - Multi-chain & custom chain guide
- `ARCHITECTURE.md` - Deep dive into system design
- `DEPLOYMENT.md` - Production deployment guide

**Happy tokenizing across all blockchains!** 🚀🌐

---

> 📚 **Full Documentation**: [GitHub Repository](https://github.com/rohan250696/Custom-RWA-System)
