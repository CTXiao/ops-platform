-- Core platform queries. Feature-specific queries live under modules/*/queries.
SELECT id, type, status, created_at FROM execution_node WHERE layer = 'execution' ORDER BY created_at DESC LIMIT 100;
SELECT id, layer, parent_id, status, progress, stuck, retry_count FROM execution_node WHERE execution_id = :execution_id ORDER BY position, id;
SELECT id, node_type, status, progress, created_at FROM execution_event WHERE execution_id = :execution_id ORDER BY id;
