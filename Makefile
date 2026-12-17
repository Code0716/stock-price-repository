.PHONY: install-tools install-build-tools install-dev-tools \
	di deps lint gen gorm-gen mock test test-e2e up down-servers cli \
	migrate-file migrate-up migrate-down migrate-down-all \
	db-init db-update \
	down docker-down volume-down format build \
	proto-setup proto-pull proto-gen proto-clean \
	api api-docker grpc-server grpc-server-docker \
	adjust-split export-yearly export-master \
	review-stats test-unit vuln-check coverage-check

## Init .env file
# .PHONY: init
# init: init-env install-tools install-dev-tools
# init-env:
# 	cp .env.example .env
	
install-tools: install-build-tools install-dev-tools
	
install-build-tools:
	go install golang.org/x/tools/cmd/goimports@latest
	go install golang.org/x/tools/cmd/stringer@latest
	go install github.com/google/wire/cmd/wire@latest

install-dev-tools:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
	go install github.com/air-verse/air@latest
	go install golang.org/x/vuln/cmd/govulncheck@latest

di:
	cd di && wire gen
	
deps:
	go get -u ./... 
	go mod download
	go mod tidy

lint:
	golangci-lint run

gen: gorm-gen
	go generate ./...

gorm-gen:
	go run _gorm_gen/main.go

mock:
	rm -rf ./mock
	go generate ./...

test: test-unit test-e2e vuln-check

test-unit: 
	ENVCODE=unit go test -v -race -coverprofile=cover.out $(shell go list ./... | grep -vE "(test|gen)/|/(mock|pb)(/|$$)")
	@go tool cover -func=cover.out | grep "total:" | tr '\t' ' '
	go tool cover -html=cover.out -o cover.html

# ユニットテストのカバレッジ下限（%）。下回ると CI が落ちる。上がったら引き上げる（下げない）
COVERAGE_MIN ?= 40

coverage-check:
	@test -f cover.out || { echo "cover.out がありません。先に make test-unit を実行してください"; exit 1; }
	@total=$$(go tool cover -func=cover.out | awk '/^total:/ {gsub("%", "", $$NF); print $$NF}'); \
	echo "coverage: $${total}% (min: $(COVERAGE_MIN)%)"; \
	if [ -n "$$GITHUB_STEP_SUMMARY" ]; then echo "Unit test coverage: **$${total}%** (min: $(COVERAGE_MIN)%)" >> "$$GITHUB_STEP_SUMMARY"; fi; \
	awk -v t="$$total" -v m="$(COVERAGE_MIN)" 'BEGIN { exit !(t + 0 >= m + 0) }' \
		|| { echo "カバレッジ $${total}% が下限 $(COVERAGE_MIN)% を下回っています"; exit 1; }

test-e2e:
	ENVCODE=e2e go test -v -race ./test/e2e/...

vuln-check:
	govulncheck ./...

cli:
	go run entrypoint/cli/main.go ${command}

adjust-split:
	go run entrypoint/cli/main.go adjust_historical_data_for_stock_split \
		--code ${code} \
		--split-date ${date} \
		--split-ratio ${ratio} \
		$(if $(dry-run),--dry-run,)
# make adjust-split code=9984 date=2025-12-29 ratio=4 dry-run=true

export-yearly:
	go run entrypoint/cli/main.go export_yearly_data --year ${year}
# make export-yearly year=2025

export-master:
	go run entrypoint/cli/main.go export_master_data
# make export-master

migrate-file:
	migrate create -ext sql -dir db-migrations/migrations -seq ${name}

migrate-up:
	migrate -path db-migrations/migrations -database mysql://root:root@tcp\(localhost:3306\)/stock_price_repository up

migrate-down:
	migrate -path db-migrations/migrations -database mysql://root:root@tcp\(localhost:3306\)/stock_price_repository down 1

migrate-down-all:
	migrate -path db-migrations/migrations -database mysql://root:root@tcp\(localhost:3306\)/stock_price_repository down

db-init:
	git submodule update --init

db-update:
	git submodule update --remote db-migrations
	git add db-migrations

down: docker-down volume-down

docker-down:
	docker compose down --volumes

volume-down:
	docker compose down --rmi all --volumes

format:
	npx sql-formatter@15.5.2 --fix  sql/_init_sql/create_database.sql

build:
	cd entrypoint/cli && GOARCH=arm GOOS=linux GOARM=7 go build -o spr-cli

up:
	@echo "Starting all services (db, redis, api, grpc-server) with Docker Compose..."
	docker compose up

api:
	@echo "Starting API server with hot reload on port 8080..."
	air -c .air.toml

api-docker:
	@echo "Starting REST API development stack (db, redis, api) with hot reload on port 8080..."
	docker compose up db redis api

# Proto definitions management
proto-setup:
	@if [ -d "proto-definitions" ]; then \
		echo "proto-definitions already exists. Use 'make proto-pull' to update."; \
	else \
		git clone https://github.com/Code0716/stock-price-proto.git proto-definitions; \
		echo "Proto definitions cloned successfully."; \
	fi

proto-pull:
	@if [ ! -d "proto-definitions" ]; then \
		echo "proto-definitions not found. Run 'make proto-setup' first."; \
		exit 1; \
	fi
	cd proto-definitions && git pull origin main

proto-gen:
	@if [ ! -d "proto-definitions" ]; then \
		echo "proto-definitions not found. Run 'make proto-setup' first."; \
		exit 1; \
	fi
	buf generate proto-definitions

proto-clean:
	rm -rf proto-definitions pb

# gRPC Server
grpc-server:
	@echo "Starting gRPC server with hot reload on port 50051..."
	air -c .air.grpc.toml

grpc-server-docker:
	@echo "Starting gRPC server with Docker Compose..."
	docker compose up grpc-server

# AI レビューゲートの記録集計（.git/review-gate/log.jsonl）
review-stats:
	@bash .claude/hooks/review-gate.sh stats $(since)
# make review-stats since=2027-01-01
