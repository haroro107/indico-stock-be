.PHONY: build run test clean docker-up docker-down deps

# Build the application
build:
	go build -o bin/indico-be main.go

# Run the application
run:
	go run main.go

# Install dependencies
deps:
	go mod tidy
	go mod download

# Start database with Docker Compose
docker-up:
	docker-compose up -d
	@echo "Waiting for database to be ready..."
	@sleep 5
	@docker-compose exec -T postgres pg_isready -U indico_user -d indico_db

# Stop database
docker-down:
	docker-compose down

# Setup and run
setup: docker-up deps
	@echo "Setup complete! Run 'make run' to start the application"

# Clean build artifacts
clean:
	rm -rf bin/
	rm -rf /tmp/settlements/

# Development setup
dev: setup run

# Test concurrent orders (requires server to be running)
test-concurrent:
	@echo "Testing concurrent orders..."
	@for i in $$(seq 1 500); do \
		curl -s -X POST http://localhost:8080/orders \
			-H "Content-Type: application/json" \
			-d '{"product_id":1,"quantity":1,"buyer_id":"user-'$$i'"}' & \
	done; \
	wait
	@echo "Concurrent test completed"

# Create a settlement job (requires server to be running)
test-settlement:
	@echo "Creating settlement job..."
	@curl -X POST http://localhost:8080/jobs/settlement \
		-H "Content-Type: application/json" \
		-d '{"from":"2025-01-01","to":"2025-01-31"}'

# View logs
logs:
	docker-compose logs postgres

# Reset database
reset-db: docker-down docker-up
	@echo "Database reset complete"