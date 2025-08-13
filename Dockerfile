# --- Estágio 1: Build ---
# Usamos uma imagem oficial do Go com Alpine Linux, que é leve.
FROM golang:1.24-alpine AS builder

# Define o diretório de trabalho dentro do contêiner.
WORKDIR /app

# Copia os arquivos de gerenciamento de dependências primeiro.
# Isso aproveita o cache do Docker: se esses arquivos não mudarem,
# o passo de download não será executado novamente.
COPY go.mod go.sum ./
RUN go mod download

# Copia todo o código-fonte do projeto.
COPY . .

# Compila a aplicação. As flags criam um executável estático,
# que não depende de bibliotecas externas do sistema.
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# --- Estágio 2: Final ---
# Começamos com uma imagem base mínima, sem o ambiente de compilação do Go.
FROM alpine:latest
WORKDIR /root/

# Copia apenas o binário compilado do estágio de build.
COPY --from=builder /app/main .

# Expõe a porta 8080, que nossa aplicação usa.
EXPOSE 8080

# Define o comando para executar a aplicação quando o contêiner iniciar.
CMD ["./main"]