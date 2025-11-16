# Build the application
build:
	go build -o pullrequest ./cmd/server

# Docker commands
compose-up:
	docker-compose up --build

compose-down:
	docker-compose down