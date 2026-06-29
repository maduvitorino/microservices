# IMPORTANTE: o contexto de build deve ser a pasta-pai que contem
# "microservices/" e "microservices-proto/" lado a lado, porque o go.mod
# usa replace => ../../microservices-proto (stubs locais).
# Ex.: docker build -f microservices/order/Dockerfile -t order ..

# ---- Estagio 1: compilacao ----
FROM golang:1.26 AS build
WORKDIR /app
# Stubs gerados do protobuf (order, payment e shipping) usados pelo replace
COPY microservices-proto/ ./microservices-proto/
# Codigo do servico Order
COPY microservices/order/ ./microservices/order/
WORKDIR /app/microservices/order
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/order ./cmd/main.go

# ---- Estagio 2: imagem final enxuta ----
FROM alpine:3.20
COPY --from=build /app/bin/order /order
EXPOSE 3000
ENTRYPOINT ["/order"]
