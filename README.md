# Microsserviços com gRPC — Order, Payment e Shipping

Projeto da disciplina de Programação Distribuída (IFPB). Três microsserviços em Go,
comunicando-se via **gRPC**, cada um seguindo a **arquitetura hexagonal** (ports & adapters).

## Arquitetura

```
                    +-------------------+
   cliente gRPC --> |   ORDER  :3000    |
                    |  (orquestrador)   |
                    +---------+---------+
                              |
            valida estoque    |  1) cobra            2) calcula frete
         (tabela no banco)    v  (se pagamento OK)   v
                    +-----------------+     +------------------+
                    | PAYMENT  :3001  |     | SHIPPING  :3002  |
                    +--------+--------+     +---------+--------+
                             |                       |
                          [ MySQL :3306 ]  (bancos: order, payment, shipping)
```

- **Order**: recebe o pedido, valida estoque e quantidade, salva, chama Payment e (somente
  se o pagamento der certo) chama Shipping. Atualiza o status do pedido (`Paid`/`Canceled`)
  e retorna o id e o prazo de entrega.
- **Payment**: registra a cobrança. Recusa valores acima de 1000 (`INVALID_ARGUMENT`).
- **Shipping**: calcula o prazo de entrega (mínimo 1 dia, +1 dia a cada 5 unidades) e
  persiste o envio.

> Os stubs gerados do protobuf ficam no repositório separado **microservices-proto**, que
> deve ser clonado **ao lado** desta pasta (os `go.mod` usam `replace => ../../microservices-proto`).

Estrutura esperada:
```
<pasta-pai>/
├── microservices/         (este repositório)
└── microservices-proto/   (repositório dos .proto e stubs)
```

## Variáveis de ambiente

| Variável | Descrição | Exemplo |
|---|---|---|
| `ENV` | ambiente; `development` liga o gRPC reflection | `development` |
| `DB_DRIVER` | driver do banco | `mysql` |
| `DATA_SOURCE_URL` | DSN do MySQL | `root:minhasenha@tcp(mysql:3306)/order` |
| `APPLICATION_PORT` | porta do serviço | `3000` |
| `PAYMENT_SERVICE_URL` | (Order) endereço do Payment | `payment:3001` |
| `SHIPPING_SERVICE_URL` | (Order) endereço do Shipping | `shipping:3002` |

---

## Como executar

### Opção 1 — Docker Compose (recomendado)

Sobe MySQL + os 3 serviços, já criando os bancos via `init.sql`:

```bash
cd microservices
docker compose up --build
```

Portas no host: Order `3000`, Payment `3001`, Shipping `3002`, MySQL `3306`.

### Opção 2 — Kubernetes (bônus)

Pré-requisito: um cluster local (Docker Desktop com Kubernetes, minikube ou kind) e as
imagens construídas localmente. As imagens devem ser construídas a partir da **pasta-pai**
(o contexto precisa enxergar `microservices-proto`):

```bash
# 1) construir as imagens (rode na pasta-pai, ao lado de microservices-proto)
docker build -f microservices/order/Dockerfile    -t order:latest    .
docker build -f microservices/payment/Dockerfile  -t payment:latest  .
docker build -f microservices/shipping/Dockerfile -t shipping:latest .

# 2) aplicar os manifests
kubectl apply -f microservices/k8s/

# 3) acompanhar
kubectl get pods -n microservices -w
```

O Order é exposto via `NodePort 30000` (acesse `localhost:30000`), ou use
`kubectl port-forward -n microservices svc/order 3000:3000`.

### Opção 3 — Local (sem container)

Pré-requisitos: Go 1.26, um MySQL acessível e os bancos `order`, `payment`, `shipping`
criados (use o `init.sql`).

```bash
# Payment
cd microservices/payment
DB_DRIVER=mysql DATA_SOURCE_URL="root:minhasenha@tcp(127.0.0.1:3306)/payment" \
  APPLICATION_PORT=3001 ENV=development go run cmd/main.go

# Shipping
cd microservices/shipping
DB_DRIVER=mysql DATA_SOURCE_URL="root:minhasenha@tcp(127.0.0.1:3306)/shipping" \
  APPLICATION_PORT=3002 ENV=development go run cmd/main.go

# Order
cd microservices/order
DB_DRIVER=mysql DATA_SOURCE_URL="root:minhasenha@tcp(127.0.0.1:3306)/order" \
  APPLICATION_PORT=3000 ENV=development \
  PAYMENT_SERVICE_URL=localhost:3001 SHIPPING_SERVICE_URL=localhost:3002 \
  go run cmd/main.go
```

> No PowerShell, defina cada variável com `$env:NOME="valor"` antes do `go run`.

---

## Como testar (grpcurl)

Como `ENV=development`, o gRPC reflection está ativo.

```bash
# pedido válido -> retorna orderId e o prazo (estimatedDeliveryDays)
grpcurl -plaintext -d '{"costumer_id":1,"order_items":[
  {"product_code":"P1","unit_price":10.0,"quantity":7},
  {"product_code":"P2","unit_price":20.0,"quantity":5}]}' \
  localhost:3000 Order/Create
```

Itens cadastrados no estoque por padrão: `P1`, `P2`, `P3`, `P4`, `P5`
(semeados automaticamente na primeira execução do Order).

Cenários de erro esperados:
- item inexistente (ex.: `P9`) → `InvalidArgument: the following items are not in stock`
- soma de quantidades > 50 → `InvalidArgument: an order cannot have more than 50 items`
- preço total > 1000 → `InvalidArgument: Payment over 1000 is not allowed.`

## Resiliência (cliente)

As chamadas do Order ao Payment e ao Shipping usam:
- **timeout** de 2s por chamada (`context.WithTimeout`), com log em `DeadlineExceeded`;
- **retry** automático (interceptor `go-grpc-middleware`) em `Unavailable`/`ResourceExhausted`,
  até 5 tentativas com backoff linear.

## Estrutura de cada serviço (hexagonal)

```
<servico>/
├── cmd/main.go                         # composição/injeção de dependências
├── config/config.go                    # variáveis de ambiente
├── Dockerfile                          # imagem do serviço (multi-stage)
└── internal/
    ├── ports/                          # interfaces (contratos): APIPort, DBPort, ...
    ├── application/core/
    │   ├── domain/                     # entidades e regras de negócio
    │   └── api/                        # casos de uso (implementa APIPort)
    └── adapters/
        ├── db/                         # adapter de persistência (gorm/MySQL)
        └── grpc/                       # adapter gRPC (servidor)
```

## Dependências

- [gRPC](https://grpc.io/) — comunicação entre serviços
- [GORM](https://gorm.io/) — ORM para persistência
- [go-grpc-middleware](https://github.com/grpc-ecosystem/go-grpc-middleware) — retry/interceptors
- [microservices-proto](https://github.com/maduvitorino/microservices-proto) — stubs gRPC gerados
