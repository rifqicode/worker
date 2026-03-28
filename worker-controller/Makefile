APP_NAME=worker-controller

.PHONY: run
run:
	go run main.go

.PHONY: migrate-up
migrate-up:
	migrate -path migrations -database "$$DB_URL" up

.PHONY: migrate-down
migrate-down:
	migrate -path migrations -database "$$DB_URL" down 1

.PHONY: migrate-force
migrate-force:
	migrate -path migrations -database "$$DB_URL" force $${VERSION}

.PHONY: migrate-create
migrate-create: 
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir migrations $$name