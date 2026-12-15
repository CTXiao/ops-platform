SELECT order_id, status, created_at, updated_at
FROM block_storage_order
WHERE order_id = :order_id;
