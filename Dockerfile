# Etapa de build
FROM golang:1.22-alpine AS builder

# Definindo o diretório de trabalho como /app
WORKDIR /app

# Copia os diretórios completos preservando a estrutura do repositório
# Supondo que o contexto de build seja a raiz do repositório
COPY whodo-api-products ./whodo-api-products
COPY whodo-api-common   ./whodo-api-common

# Define o diretório de trabalho para o módulo order
WORKDIR /app/whodo-api-products

# Agora, o replace "replace GoModuleCommon => ../whodo-api-common" será resolvido corretamente
RUN go mod download

# Compila a aplicação
RUN CGO_ENABLED=0 GOOS=linux go build -o myapp ./cmd/myapp

# Etapa final: cria a imagem leve
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/whodo-api-products/myapp .

EXPOSE 8035

CMD ["./myapp"]
