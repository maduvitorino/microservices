# IMPORTANTE: o contexto de build deve ser a pasta-pai que contem
# "microservices/" e "microservices-proto/" lado a lado, porque o go.mod
# usa replace => ../../microservices-proto (stubs locais).
# Ex.: docker build -f microservices/shipping/Dockerfile -t shipping ..

# ---- Estagio 1: compilacao ----
FROM golang:1.26 AS build
WORKDIR /app
COPY microservices-proto/ ./microservices-proto/
COPY microservices/shipping/ ./microservices/shipping/
WORKDIR /app/microservices/shipping
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/shipping ./cmd/main.go

# ---- Estagio 2: imagem final enxuta ----
FROM alpine:3.20
COPY --from=build /app/bin/shipping /shipping
EXPOSE 3002
ENTRYPOINT ["/shipping"]
