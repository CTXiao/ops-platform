SELECT instance_id, asset_id, ip, port, version, collected_at
FROM mysql_instance
WHERE asset_id = :asset_id OR instance_id = :instance_id;
