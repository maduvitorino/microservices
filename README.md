# microservices

Microsserviço **Order** implementado em Go com arquitetura hexagonal e comunicação via gRPC.

## Estrutura

```
order/
├── cmd/main.go                          # Ponto de entrada
├── config/config.go                     # Variáveis de ambiente
└── internal/
    ├── adapters/
    │   ├── db/db.go                     # Adaptador MySQL (GORM)
    │   └── grpc/server.go               # Adaptador gRPC
    ├── application/core/
    │   ├── api/api.go                   # Lógica de negócio
    │   └── domain/order.go             # Entidades do domínio
    └── ports/
        ├── api.go                       # Interface APIPort
        └── db.go                        # Interface DBPort
```

## Variáveis de ambiente

| Variável | Descrição | Exemplo |
|----------|-----------|---------|
| `DATA_SOURCE_URL` | DSN de conexão com o MySQL | `root:senha@tcp(127.0.0.1:3306)/order` |
| `APPLICATION_PORT` | Porta gRPC do serviço | `3000` |
| `ENV` | Ambiente de execução | `development` |

## Executando

**1. Suba o banco de dados:**
```bash
docker run -p 3306:3306 -e MYSQL_ROOT_PASSWORD=minhasenha -e MYSQL_DATABASE=order mysql
```

**2. Execute o serviço:**
```bash
DATA_SOURCE_URL=root:minhasenha@tcp(127.0.0.1:3306)/order \
APPLICATION_PORT=3000 \
ENV=development \
go run cmd/main.go
```

## Testando

```bash
grpcurl -d '{"user_id": 123, "order_items": [{"product_code": "prod", "quantity": 4, "unit_price": 12}]}' \
  -plaintext localhost:3000 Order/Create
```

## Dependências

- [gRPC](https://grpc.io/) — comunicação entre serviços
- [GORM](https://gorm.io/) — ORM para persistência
- [mysql driver](https://github.com/go-sql-driver/mysql) — driver MySQL
- [microservices-proto](https://github.com/maduvitorino/microservices-proto) — stubs gRPC gerados
