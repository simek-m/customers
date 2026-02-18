BINARY=customers-server
GOLANGCI_LINT_VERSION=v1.64.8
GORM_CLI_VERSION=v0.2.4

.PHONY: fmt lint gorm-gen run-db run-server run-server-docker integration-test run-compose clean

fmt:
	go fmt ./...

lint:
	go run github.com/golangci/golangci-lint/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) \
		run

gorm-gen:
	go run gorm.io/cli/gorm@$(GORM_CLI_VERSION) gen -i ./internal/storage -o ./internal/storage/generated

run-db:
	docker run --rm --name customers-db \
		-p 3306:3306 \
		-e MYSQL_DATABASE=customers \
		-e MYSQL_USER=customers \
		-e MYSQL_PASSWORD=customers \
		-e MYSQL_ALLOW_EMPTY_PASSWORD=yes \
		mariadb:12.2.2

run-server:
	go run ./cmd/customers-server

run-server-docker:
	docker build -t $(BINARY) .
	docker run --rm --name $(BINARY) \
		-p 8080:8080 \
		-e DB_HOST=host.docker.internal \
		$(BINARY)

integration-test:
	go test -race -v ./integration_test.go

run-compose:
	mkdir -p .data
	podman-compose up --build

clean:
	rm -rf .data
