-- name: InsertOrder :exec
INSERT INTO orders (id, price, tax, final_price)
VALUES (
    sqlc.arg('id'),
    sqlc.arg('price')::float8,
    sqlc.arg('tax')::float8,
    sqlc.arg('final_price')::float8
);

-- name: ListOrders :many
SELECT id,
       price::float8       AS price,
       tax::float8         AS tax,
       final_price::float8 AS final_price
FROM orders
ORDER BY created_at ASC;
