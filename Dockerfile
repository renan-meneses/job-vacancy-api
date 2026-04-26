# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Instalar dependências do sistema
RUN apk add --no-cache git bash curl

# Copiar go mod e sum
COPY go.mod go.sum* ./
RUN go mod download

# Copiar código fonte
COPY . .

# Build da aplicação
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o api ./cmd/api/main.go

# Executar stage
FROM alpine:latest

WORKDIR /app

# Instalar dependências necessárias para runtime
RUN apk add --no-cache ca-certificates curl bash tzdata

# Criar diretório de uploads
RUN mkdir -p /app/uploads/cvs

# Copiar binário do builder
COPY --from=builder /app/api .

# Permissões
RUN chmod +x /app/api && chmod -R 777 /app/uploads

# Expor porta
EXPOSE 8080

#healthcheck
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD curl -f http://localhost:8080/health || exit 1

# Comando de entrada
CMD ["./api"]