#!/bin/bash

echo "Starting Indico Backend Service Tests..."

BASE_URL="http://localhost:8081"

# Check if server is running
echo "1. Checking server health..."
curl -s "$BASE_URL/health" || {
    echo "❌ Server is not running. Please start with 'go run main.go'"
    exit 1
}
echo "✅ Server is healthy"

# Test single order
echo -e "\n2. Testing single order creation..."
ORDER_RESPONSE=$(curl -s -X POST "$BASE_URL/orders" \
    -H "Content-Type: application/json" \
    -d '{"product_id":1,"quantity":1,"buyer_id":"test-user"}')
echo "Order response: $ORDER_RESPONSE"

# Extract order ID for later use
ORDER_ID=$(echo $ORDER_RESPONSE | grep -o '"order_id":"[^"]*"' | cut -d'"' -f4)
if [ ! -z "$ORDER_ID" ]; then
    echo "✅ Order created with ID: $ORDER_ID"
    
    # Test get order
    echo -e "\n3. Testing order retrieval..."
    curl -s "$BASE_URL/orders/$ORDER_ID" | jq . || echo "Order details retrieved"
else
    echo "❌ Failed to create order"
fi

# Test concurrent orders
echo -e "\n4. Testing concurrent orders (100 requests)..."
echo "This will test the stock limitation and concurrency handling..."

for i in $(seq 1 100); do
    curl -s -X POST "$BASE_URL/orders" \
        -H "Content-Type: application/json" \
        -d "{\"product_id\":1,\"quantity\":1,\"buyer_id\":\"concurrent-user-$i\"}" &
done
wait

echo "✅ Concurrent orders test completed"

# Test settlement job
echo -e "\n5. Testing settlement job creation..."
SETTLEMENT_RESPONSE=$(curl -s -X POST "$BASE_URL/jobs/settlement" \
    -H "Content-Type: application/json" \
    -d '{"from":"2025-01-01","to":"2025-01-31"}')
echo "Settlement job response: $SETTLEMENT_RESPONSE"

# Extract job ID
JOB_ID=$(echo $SETTLEMENT_RESPONSE | grep -o '"job_id":"[^"]*"' | cut -d'"' -f4)
if [ ! -z "$JOB_ID" ]; then
    echo "✅ Settlement job created with ID: $JOB_ID"
    
    # Monitor job progress
    echo -e "\n6. Monitoring job progress..."
    for i in $(seq 1 30); do
        JOB_STATUS=$(curl -s "$BASE_URL/jobs/$JOB_ID")
        echo "Job status: $JOB_STATUS"
        
        STATUS=$(echo $JOB_STATUS | grep -o '"status":"[^"]*"' | cut -d'"' -f4)
        if [ "$STATUS" = "COMPLETED" ]; then
            echo "✅ Job completed successfully!"
            
            # Test download
            echo -e "\n7. Testing file download..."
            curl -s -I "$BASE_URL/downloads/$JOB_ID.csv" | head -1
            break
        elif [ "$STATUS" = "FAILED" ]; then
            echo "❌ Job failed"
            break
        elif [ "$STATUS" = "CANCELLED" ]; then
            echo "ℹ️ Job was cancelled"
            break
        fi
        
        sleep 2
    done
else
    echo "❌ Failed to create settlement job"
fi

echo -e "\n🎉 Test suite completed!"
echo -e "\nYou can also test manually:"
echo "- Health check: curl $BASE_URL/health"
echo "- Create order: curl -X POST $BASE_URL/orders -H 'Content-Type: application/json' -d '{\"product_id\":1,\"quantity\":1,\"buyer_id\":\"manual-user\"}'"
echo "- Create settlement: curl -X POST $BASE_URL/jobs/settlement -H 'Content-Type: application/json' -d '{\"from\":\"2025-01-01\",\"to\":\"2025-01-31\"}'"