#!/bin/bash

echo "🚀 Indico Backend Performance Test Suite"
echo "========================================"

BASE_URL="http://localhost:8081"
RESULTS_DIR="./performance_results"
mkdir -p "$RESULTS_DIR"

# Check if server is running
echo "Checking if server is running..."
curl -s "$BASE_URL/health" > /dev/null || {
    echo "❌ Server is not running. Please start with 'go run main.go'"
    exit 1
}
echo "✅ Server is running"

# Test 1: Single order latency
echo -e "\n📊 Test 1: Single Order Latency"
echo "Creating 10 individual orders to measure latency..."
for i in {1..10}; do
    start_time=$(date +%s%3N)
    curl -s -X POST "$BASE_URL/orders" \
        -H "Content-Type: application/json" \
        -d "{\"product_id\":1,\"quantity\":1,\"buyer_id\":\"perf-test-$i\"}" > /dev/null
    end_time=$(date +%s%3N)
    latency=$((end_time - start_time))
    echo "Order $i: ${latency}ms"
done

# Test 2: Concurrent order stress test
echo -e "\n🔥 Test 2: Concurrent Order Stress Test"
echo "Testing with 200 concurrent orders (expect stock exhaustion)..."

start_time=$(date +%s%3N)

# Launch concurrent requests
for i in {1..200}; do
    curl -s -X POST "$BASE_URL/orders" \
        -H "Content-Type: application/json" \
        -d "{\"product_id\":1,\"quantity\":1,\"buyer_id\":\"concurrent-$i\"}" \
        > "$RESULTS_DIR/order_$i.log" 2>&1 &
done

# Wait for all to complete
wait

end_time=$(date +%s%3N)
total_time=$((end_time - start_time))

# Analyze results
success_count=$(grep -l "order_id" "$RESULTS_DIR"/order_*.log | wc -l)
out_of_stock_count=$(grep -l "OUT_OF_STOCK" "$RESULTS_DIR"/order_*.log | wc -l)
error_count=$(ls "$RESULTS_DIR"/order_*.log | wc -l)
error_count=$((error_count - success_count - out_of_stock_count))

echo "Results:"
echo "  - Total requests: 200"
echo "  - Successful orders: $success_count"
echo "  - Out of stock responses: $out_of_stock_count"
echo "  - Other errors: $error_count"
echo "  - Total time: ${total_time}ms"
echo "  - Requests per second: $(echo "scale=2; 200000 / $total_time" | bc)"

# Test 3: Settlement job performance
echo -e "\n⚡ Test 3: Settlement Job Performance"
echo "Creating settlement job for full dataset..."

job_start_time=$(date +%s)

# Create settlement job
SETTLEMENT_RESPONSE=$(curl -s -X POST "$BASE_URL/jobs/settlement" \
    -H "Content-Type: application/json" \
    -d '{"from":"2025-01-01","to":"2025-01-31"}')

JOB_ID=$(echo $SETTLEMENT_RESPONSE | grep -o '"job_id":"[^"]*"' | cut -d'"' -f4)

if [ -z "$JOB_ID" ]; then
    echo "❌ Failed to create settlement job"
    exit 1
fi

echo "Settlement job created: $JOB_ID"
echo "Monitoring progress..."

# Monitor job progress
while true; do
    JOB_STATUS=$(curl -s "$BASE_URL/jobs/$JOB_ID")
    STATUS=$(echo $JOB_STATUS | grep -o '"status":"[^"]*"' | cut -d'"' -f4)
    PROGRESS=$(echo $JOB_STATUS | grep -o '"progress":[0-9]*' | cut -d':' -f2)
    PROCESSED=$(echo $JOB_STATUS | grep -o '"processed":[0-9]*' | cut -d':' -f2)
    TOTAL=$(echo $JOB_STATUS | grep -o '"total":[0-9]*' | cut -d':' -f2)
    
    current_time=$(date +%s)
    elapsed=$((current_time - job_start_time))
    
    echo "  Status: $STATUS, Progress: ${PROGRESS}%, Processed: ${PROCESSED}/${TOTAL}, Time: ${elapsed}s"
    
    if [ "$STATUS" = "COMPLETED" ]; then
        echo "✅ Settlement job completed successfully!"
        
        # Calculate performance metrics
        records_per_second=$(echo "scale=2; $TOTAL / $elapsed" | bc)
        echo "  - Processing rate: $records_per_second records/second"
        
        # Test download
        echo "Testing file download..."
        curl -s -I "$BASE_URL/downloads/$JOB_ID.csv" | head -1
        
        break
    elif [ "$STATUS" = "FAILED" ]; then
        echo "❌ Settlement job failed"
        break
    elif [ "$STATUS" = "CANCELLED" ]; then
        echo "ℹ️ Settlement job was cancelled"
        break
    fi
    
    sleep 3
done

# Test 4: Memory usage simulation
echo -e "\n💾 Test 4: Resource Usage Test"
echo "Creating multiple concurrent settlement jobs..."

for i in {1..3}; do
    curl -s -X POST "$BASE_URL/jobs/settlement" \
        -H "Content-Type: application/json" \
        -d "{\"from\":\"2025-01-0$i\",\"to\":\"2025-01-0$((i+1))\"}" &
done

echo "Multiple jobs created. Monitor system resources with 'top' or Task Manager"
echo "Jobs should process concurrently with configured worker pool"

# Cleanup
echo -e "\n🧹 Cleanup"
rm -f "$RESULTS_DIR"/order_*.log

echo -e "\n🎉 Performance test suite completed!"
echo "Key metrics to monitor:"
echo "  - Order creation latency: Should be < 100ms"
echo "  - Concurrent order handling: No deadlocks or crashes"
echo "  - Settlement processing: > 10,000 records/second"
echo "  - Memory usage: Should remain stable during processing"