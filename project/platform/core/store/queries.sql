-- Core platform queries. Feature-specific queries live under mod-*/queries.
SELECT id, type, title, status, created_at FROM task ORDER BY created_at DESC LIMIT 100;
SELECT id, task_id, path, status, heartbeat_at, stuck FROM task_node WHERE task_id = :task_id;
SELECT id, task_id, node_id, title, status FROM task_step WHERE task_id = :task_id;
