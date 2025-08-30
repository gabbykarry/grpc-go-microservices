.PHONY: help start stop restart clean prune logs ps shell test

# Default target
help:
	@echo "E-commerce Microservices Management"
	@echo ""
	@echo "Usage:"
	@echo "  make start       - Start all services"
	@echo "  make stop        - Stop all services"
	@echo "  make restart     - Restart all services"
	@echo "  make clean       - Stop and remove all containers"
	@echo "  make prune       - Remove all unused Docker resources (DANGER!)"
	@echo "  make logs        - Show logs for all services"
	@echo "  make logs-[service] - Show logs for specific service"
	@echo "  make ps          - Show running containers"
	@echo "  make shell-[service] - Open shell in specific service"
	@echo "  make test        - Run API tests"
	@echo "  make status      - Show health status of all services"
	@echo ""
	@echo "Services: api-gateway, product-service, order-service, user-service"
	@echo "Databases: postgres-products, postgres-orders, postgres-users"

# Start services
start:
	@echo "Starting all services..."
	docker-compose up -d
	@echo "Services started. Use 'make logs' to view logs."

# Stop services
stop:
	@echo "Stopping all services..."
	docker-compose down
	@echo "Services stopped."

# Restart services
restart: stop start
	@echo "Services restarted."

# Stop and remove all containers
clean:
	@echo "Stopping and removing all containers..."
	docker-compose down --rmi all --volumes --remove-orphans
	@echo "All containers removed."

# Nuclear option: Remove all unused Docker resources
prune:
	@echo "WARNING: This will remove ALL unused Docker resources!"
	@echo "This includes:"
	@echo "  - Stopped containers"
	@echo "  - All networks not used by at least one container"
	@echo "  - All dangling images"
	@echo "  - All build cache"
	@read -p "Are you sure? (y/N) " confirm && [ $$confirm = y ] || [ $$confirm = Y ] || exit 1
	docker system prune -a --volumes --force
	@echo "Docker system pruned."

# Show logs for all services
logs:
	@echo "Showing logs for all services (Ctrl+C to exit)..."
	docker-compose logs -f

# Show logs for specific service
logs-api:
	docker-compose logs -f api-gateway

logs-product:
	docker-compose logs -f product-service

logs-order:
	docker-compose logs -f order-service

logs-user:
	docker-compose logs -f user-service

logs-db-products:
	docker-compose logs -f postgres-products

logs-db-orders:
	docker-compose logs -f postgres-orders

logs-db-users:
	docker-compose logs -f postgres-users

# Show running containers
ps:
	@echo "Running containers:"
	docker-compose ps

# Open shell in specific service
shell-api:
	docker-compose exec api-gateway sh

shell-product:
	docker-compose exec product-service sh

shell-order:
	docker-compose exec order-service sh

shell-user:
	docker-compose exec user-service sh

shell-db-products:
	docker-compose exec postgres-products psql -U admin products_db

shell-db-orders:
	docker-compose exec postgres-orders psql -U admin orders_db

shell-db-users:
	docker-compose exec postgres-users psql -U admin users_db

# Run tests
test:
	@echo "Running API tests..."
	./test-api.sh

# Show health status
status:
	@echo "Service Health Status:"
	@for service in $$(docker-compose ps --services); do \
		status=$$(docker-compose ps -q $$service | xargs docker inspect -f '{{.State.Status}}' 2>/dev/null || echo "not running"); \
		health=$$(docker-compose ps -q $$service | xargs docker inspect -f '{{.State.Health.Status}}' 2>/dev/null || echo "no healthcheck"); \
		printf "%-20s: %-12s (health: %s)\n" $$service $$status $$health; \
	done

# Build services without cache
rebuild:
	@echo "Rebuilding all services without cache..."
	docker-compose build --no-cache
	@echo "Services rebuilt."

# View resource usage
stats:
	@echo "Container Resource Usage:"
	docker stats --format "table {{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.NetIO}}\t{{.BlockIO}}"

# Backup databases
backup:
	@echo "Backing up databases..."
	@mkdir -p backups/$$(date +%Y%m%d_%H%M%S)
	docker-compose exec postgres-products pg_dump -U admin products_db > backups/$$(date +%Y%m%d_%H%M%S)/products_db.sql
	docker-compose exec postgres-orders pg_dump -U admin orders_db > backups/$$(date +%Y%m%d_%H%M%S)/orders_db.sql
	docker-compose exec postgres-users pg_dump -U admin users_db > backups/$$(date +%Y%m%d_%H%M%S)/users_db.sql
	@echo "Backups created in backups/$$(date +%Y%m%d_%H%M%S)/"

# Remove specific volumes
clean-volumes:
	@echo "Removing all database volumes..."
	docker-compose down --volumes
	@echo "Volumes removed."

# Quick restart for development
dev-restart:
	@echo "Quick restart (stop, build, start)..."
	docker-compose down
	docker-compose up -d --build
	@echo "Dev restart completed."