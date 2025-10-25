# Indico Backend Service

Go + Gin service for product ordering with limited stock and background settlement processing.

## Quick Start

### 1. Start Database
```bash
docker-compose up -d
```

### 2. Run Application
```bash
go mod tidy
go run main.go
```

Server runs on `http://localhost:8081`

## API Endpoints

### Health Check
```bash
GET /health
```

### Orders

**Create Order:**
```bash
POST /orders
{
  "product_id": 1,
  "quantity": 1,
  "buyer_id": "user-123"
}
```

**Get Order:**
```bash
GET /orders/{order_id}
```

### Settlement Jobs

**Create Job:**
```bash
POST /jobs/settlement
{
  "from": "2025-01-01",
  "to": "2025-01-31"
}
```

**Get Job Status:**
```bash
GET /jobs/{job_id}
```

**Cancel Job:**
```bash
POST /jobs/{job_id}/cancel
```

**Download CSV:**
```bash
GET /downloads/{job_id}.csv
```

## Test Commands

### Health Check
```bash
curl http://localhost:8081/health
```

### Create Order
```bash
curl -X POST http://localhost:8081/orders \
  -H "Content-Type: application/json" \
  -d '{"product_id":1,"quantity":1,"buyer_id":"test-user"}'
```

### Test Concurrent Orders (500 requests)
```bash
for i in {1..500}; do
  curl -X POST http://localhost:8081/orders \
    -H "Content-Type: application/json" \
    -d '{"product_id":1,"quantity":1,"buyer_id":"user-'$i'"}' &
done
wait
```
Expected: Only first 100 succeed, rest get "OUT_OF_STOCK"

### Create Settlement Job
```bash
curl -X POST http://localhost:8081/jobs/settlement \
  -H "Content-Type: application/json" \
  -d '{"from":"2025-01-01","to":"2025-01-31"}'
```

### Monitor Job Progress
```bash
# Replace JOB_ID with actual job ID from previous response
curl http://localhost:8081/jobs/JOB_ID
```

## Automated Testing
```bash
# Windows
scripts\test.bat

# Unix/Linux/macOS
bash scripts/test.sh
```
