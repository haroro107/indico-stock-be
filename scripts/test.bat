@echo off
echo Starting Indico Backend Service Tests...

set BASE_URL=http://localhost:8081

:: Check if server is running
echo 1. Checking server health...
curl -s "%BASE_URL%/health" >nul 2>&1
if %errorlevel% neq 0 (
    echo ❌ Server is not running. Please start with 'go run main.go'
    exit /b 1
)
echo ✅ Server is healthy

:: Test single order
echo.
echo 2. Testing single order creation...
curl -s -X POST "%BASE_URL%/orders" -H "Content-Type: application/json" -d "{\"product_id\":1,\"quantity\":1,\"buyer_id\":\"test-user\"}"
echo.

:: Test settlement job
echo.
echo 3. Testing settlement job creation...
curl -s -X POST "%BASE_URL%/jobs/settlement" -H "Content-Type: application/json" -d "{\"from\":\"2025-01-01\",\"to\":\"2025-01-31\"}"
echo.

echo.
echo 🎉 Basic test completed!
echo.
echo You can also test manually:
echo - Health check: curl %BASE_URL%/health
echo - Create order: curl -X POST %BASE_URL%/orders -H "Content-Type: application/json" -d "{\"product_id\":1,\"quantity\":1,\"buyer_id\":\"manual-user\"}"
echo - Create settlement: curl -X POST %BASE_URL%/jobs/settlement -H "Content-Type: application/json" -d "{\"from\":\"2025-01-01\",\"to\":\"2025-01-31\"}"