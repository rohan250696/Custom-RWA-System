# Deployment Guide

> 🌐 **GitHub Repository**: [rohan250696/Custom-RWA-System](https://github.com/rohan250696/Custom-RWA-System)

## Prerequisites

### Development
- Docker & Docker Compose
- Go 1.21+
- Node.js 18+
- PostgreSQL 15+
- MongoDB 6+
- Redis 7+

### Production
- Kubernetes cluster or container orchestration platform
- Cloud provider (AWS, GCP, Azure)
- Domain name and SSL certificates
- Blockchain RPC endpoints
- AWS KMS or HashiCorp Vault

## Quick Start (Development)

### 1. Clone the Repository
```bash
git clone https://github.com/yourusername/custom-rwa-system.git
cd custom-rwa-system
```

### 2. Environment Configuration

#### Backend
```bash
cd backend
cp .env.example .env
# Edit .env with your configuration
```

Key variables to configure:
- `JWT_SECRET`: Strong random secret for JWT signing
- `EVM_RPC_URL`: Ethereum RPC endpoint (Infura, Alchemy, etc.)
- `SOLANA_RPC_URL`: Solana RPC endpoint
- Blockchain private keys (for development only)

#### Frontend
```bash
cd frontend
cp .env.local.example .env.local
# Edit .env.local
```

Set:
- `NEXT_PUBLIC_API_URL`: Backend API URL
- `NEXT_PUBLIC_WALLETCONNECT_PROJECT_ID`: WalletConnect project ID

### 3. Start with Docker Compose

```bash
# From project root
make start

# Or manually
docker-compose up -d
```

Services will be available at:
- Frontend: http://localhost:3000
- Backend API: http://localhost:8080
- PostgreSQL: localhost:5432
- MongoDB: localhost:27017
- Redis: localhost:6379

### 4. Verify Installation

```bash
# Check service health
docker-compose ps

# View logs
make logs

# Test backend
curl http://localhost:8080/health

# Test frontend
open http://localhost:3000
```

## Development Workflow

### Backend Development

```bash
# Install dependencies
cd backend
go mod download

# Run locally (without Docker)
make dev-backend

# Or
go run cmd/api-gateway/main.go

# Run tests
make test-backend
```

### Frontend Development

```bash
# Install dependencies
cd frontend
npm install

# Run development server
make dev-frontend

# Or
npm run dev

# Build for production
npm run build
```

### Smart Contract Development

```bash
cd contracts/evm

# Install dependencies
npm install

# Compile contracts
npm run compile

# Run tests
npm test

# Deploy to testnet
npm run deploy:testnet

# Deploy to mainnet (be careful!)
npm run deploy:mainnet
```

## Production Deployment

### 1. Infrastructure Setup

#### Using Kubernetes

Create namespace:
```bash
kubectl create namespace rwa-system
```

#### Database Setup

**PostgreSQL:**
```bash
# Using managed service (recommended)
# AWS RDS, Google Cloud SQL, Azure Database

# Or self-hosted with high availability
kubectl apply -f k8s/postgres-statefulset.yaml
```

**MongoDB:**
```bash
# Use MongoDB Atlas or self-hosted replica set
kubectl apply -f k8s/mongodb-statefulset.yaml
```

**Redis:**
```bash
# Use Redis Cloud or self-hosted cluster
kubectl apply -f k8s/redis-cluster.yaml
```

### 2. Backend Deployment

#### Build Docker Image
```bash
cd backend
docker build -t your-registry/rwa-backend:v1.0.0 .
docker push your-registry/rwa-backend:v1.0.0
```

#### Deploy to Kubernetes
```bash
# Create ConfigMap for configuration
kubectl create configmap rwa-backend-config \
  --from-env-file=.env.production \
  -n rwa-system

# Create Secret for sensitive data
kubectl create secret generic rwa-backend-secrets \
  --from-literal=jwt-secret=your-secret \
  --from-literal=evm-private-key=your-key \
  -n rwa-system

# Deploy
kubectl apply -f k8s/backend-deployment.yaml
kubectl apply -f k8s/backend-service.yaml
```

### 3. Frontend Deployment

#### Build Docker Image
```bash
cd frontend
docker build -t your-registry/rwa-frontend:v1.0.0 .
docker push your-registry/rwa-frontend:v1.0.0
```

#### Deploy to Kubernetes
```bash
kubectl apply -f k8s/frontend-deployment.yaml
kubectl apply -f k8s/frontend-service.yaml
```

#### Or Deploy to Vercel
```bash
# Install Vercel CLI
npm i -g vercel

# Deploy
cd frontend
vercel --prod
```

### 4. Ingress & SSL

```bash
# Install cert-manager for SSL
kubectl apply -f https://github.com/cert-manager/cert-manager/releases/download/v1.13.0/cert-manager.yaml

# Create ingress with SSL
kubectl apply -f k8s/ingress.yaml
```

### 5. Monitoring & Logging

#### Prometheus & Grafana
```bash
# Install using Helm
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm install prometheus prometheus-community/kube-prometheus-stack -n monitoring
```

#### Logging (ELK Stack)
```bash
kubectl apply -f k8s/elasticsearch.yaml
kubectl apply -f k8s/logstash.yaml
kubectl apply -f k8s/kibana.yaml
```

## Environment-Specific Configurations

### Development
```env
ENVIRONMENT=development
LOG_LEVEL=debug
CORS_ALLOWED_ORIGINS=http://localhost:3000
RATE_LIMIT_REQUESTS=1000
```

### Staging
```env
ENVIRONMENT=staging
LOG_LEVEL=info
CORS_ALLOWED_ORIGINS=https://staging.yourdomain.com
RATE_LIMIT_REQUESTS=100
```

### Production
```env
ENVIRONMENT=production
LOG_LEVEL=warn
CORS_ALLOWED_ORIGINS=https://yourdomain.com
RATE_LIMIT_REQUESTS=100
USE_AWS_KMS=true
```

## Database Migrations

```bash
# Create migration
cd backend
go run cmd/migrate/main.go create add_new_table

# Run migrations
go run cmd/migrate/main.go up

# Rollback
go run cmd/migrate/main.go down
```

## Backup & Recovery

### Database Backups

**PostgreSQL:**
```bash
# Backup
pg_dump -h localhost -U rwa_user rwa_system > backup.sql

# Restore
psql -h localhost -U rwa_user rwa_system < backup.sql
```

**MongoDB:**
```bash
# Backup
mongodump --uri="mongodb://localhost:27017" --db=rwa_metadata

# Restore
mongorestore --uri="mongodb://localhost:27017" dump/
```

### Automated Backups
```bash
# Set up cron job for daily backups
0 2 * * * /path/to/backup-script.sh
```

## Security Checklist

- [ ] Strong JWT secret (32+ characters)
- [ ] SSL/TLS certificates installed
- [ ] Database passwords rotated regularly
- [ ] Private keys stored in KMS/Vault
- [ ] Rate limiting enabled
- [ ] CORS properly configured
- [ ] API authentication enabled
- [ ] Blockchain private keys secured
- [ ] Smart contracts audited
- [ ] Monitoring and alerting configured

## Scaling Strategies

### Horizontal Scaling
```bash
# Scale backend pods
kubectl scale deployment rwa-backend --replicas=5 -n rwa-system

# Auto-scaling
kubectl autoscale deployment rwa-backend \
  --cpu-percent=70 \
  --min=2 \
  --max=10 \
  -n rwa-system
```

### Database Scaling
- PostgreSQL: Read replicas + connection pooling
- MongoDB: Sharding for large datasets
- Redis: Clustering for high availability

## Troubleshooting

### Backend Not Starting
```bash
# Check logs
make logs-backend

# Common issues:
# 1. Database connection failed → Check DB credentials
# 2. Port already in use → Change PORT in .env
# 3. Missing dependencies → Run go mod download
```

### Frontend Build Errors
```bash
# Clear cache
rm -rf .next node_modules
npm install
npm run build
```

### Database Connection Issues
```bash
# Test PostgreSQL connection
psql -h localhost -U rwa_user -d rwa_system

# Test MongoDB connection
mongosh mongodb://localhost:27017/rwa_metadata
```

## Maintenance

### Regular Tasks
- **Daily**: Check logs and monitoring dashboards
- **Weekly**: Review security alerts, update dependencies
- **Monthly**: Database optimization, backup verification
- **Quarterly**: Security audit, performance review

### Updates
```bash
# Update backend dependencies
cd backend
go get -u ./...
go mod tidy

# Update frontend dependencies
cd frontend
npm update

# Update Docker images
docker-compose pull
docker-compose up -d
```

## Support & Resources

- Documentation: `/docs`
- API Reference: `http://localhost:8080/swagger`
- Issues: GitHub Issues
- Discord: [Your Discord Link]

## License

MIT License - see LICENSE file for details
