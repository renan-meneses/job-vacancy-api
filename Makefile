.PHONY: all build run test clean docker-build docker-up docker-down migrate swagger

# Variáveis
APP_NAME=job-vacancy-api
PORT=8080

all: build

# Build da aplicação
build:
	go build -o $(APP_NAME) ./cmd/api

# Executar aplicação
run:
	go run ./cmd/api

# Executar com hot reload ( requer air )
dev:
	air

# Download de dependências
deps:
	go mod download
	go mod tidy

# Testes
test:
	go test -v ./...

# Testes com coverage
test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Limpar arquivos build
clean:
	rm -f $(APP_NAME)
	rm -f coverage.out coverage.html

# Docker build
docker-build:
	docker build -t $(APP_NAME) .

# Docker compose up
docker-up:
	docker-compose up -d --build

# Docker compose down
docker-down:
	docker-compose down

# Docker compose logs
docker-logs:
	docker-compose logs -f

# Conectar ao banco via psql
db-connect:
	docker exec -it job-vacancy-db psql -U postgres -d jobvacancy

# Gerar Swagger
swagger:
	swag init -g ./cmd/api/main.go -o ./docs

# Instalar Air (hot reload)
install-air:
	go install github.com/cosmtrek/air@latest

# Setup inicial
setup: deps migrate

# Migrações
migrate:
	@echo "Executando migrações..."
	@go run ./cmd/api

# Parar todos os containers
stop:
	docker-compose down -v

# Reiniciar
restart: docker-down docker-up

# Status do Docker
status:
	docker-compose ps

# Reorganizar imports
fmt:
	go fmt ./...

# Verificar código
vet:
	go vet ./...

# Lint
lint:
	golangci-lint run

# Build para produção
prod-build:
	CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o $(APP_NAME) ./cmd/api

# Help
help:
	@echo "Targets disponíveis:"
	@echo "  make build          - Build da aplicação"
	@echo "  make run           - Executar aplicação"
	@echo "  make dev           - Executar com hot reload"
	@echo "  make deps          - Baixar dependências"
	@echo "  make test          - Executar testes"
	@echo "  make test-coverage - Executar testes com coverage"
	@echo "  make clean         - Limpar arquivos build"
	@echo "  make docker-build  - Build imagem Docker"
	@echo "  make docker-up      - Subir containers Docker"
	@echo "  make docker-down    - Parar containers Docker"
	@echo "  make db-connect    - Conectar ao banco PostgreSQL"
	@echo "  make swagger       - Gerar documentação Swagger"
	@echo "  make setup         - Setup inicial (deps + migrate)"
	@echo "  make stop          - Parar todos os containers"
	@echo "  make restart       - Reiniciar containers"
	@echo "  make fmt           - Formatar código"
	@echo "  make vet           - Verificar código"
	@echo "  make help          - Mostrar help"