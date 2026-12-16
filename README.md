# Clean Architecture: Listagem de Orders

Um único caso de uso, `ListOrdersUseCase`, lista os pedidos. REST, gRPC e GraphQL chamam esse mesmo caso de uso. A criação de pedidos existe para popular o banco.

## Executar

```bash
docker compose up --build
```

`docker compose up` também sobe tudo: o PostgreSQL, as migrações e a aplicação. A aplicação espera o banco responder antes de migrar e escutar.

## Portas

- REST: `http://localhost:8000` — `POST /order` e `GET /order`
- gRPC: `localhost:50051` — `order.v1.OrderService/ListOrders` e `CreateOrder` (reflection ligada)
- GraphQL: `http://localhost:8080/query` — query `ListOrders`. O GraphiQL abre em `http://localhost:8080/`
- PostgreSQL: `localhost:5432`

## Exemplos

Criar e listar via REST. As mesmas chamadas estão em `api.http`.

```bash
curl -sS -X POST http://localhost:8000/order \
  -H 'Content-Type: application/json' \
  -d '{"price": 10.5, "tax": 1.5}'

curl -sS http://localhost:8000/order
```

A listagem REST devolve um array JSON com `id`, `price`, `tax` e `final_price`.

GraphQL:

```bash
curl -sS http://localhost:8080/query \
  -H 'Content-Type: application/json' \
  -d '{"query":"{ ListOrders { id price tax finalPrice } }"}'
```

gRPC, com [grpcurl](https://github.com/fullstorydev/grpcurl):

```bash
grpcurl -plaintext -d '{"price": 10.5, "tax": 1.5}' \
  localhost:50051 order.v1.OrderService/CreateOrder

grpcurl -plaintext localhost:50051 order.v1.OrderService/ListOrders
```

## Arquitetura

O domínio define `Order` e a interface `OrderRepository`. Os casos de uso só dependem dessa interface. O PostgreSQL fica em `internal/infra/database`: o SQL está nas queries do sqlc, e `pgx` é o driver. As migrações em `migrations/sql` sobem com `golang-migrate` na inicialização.
