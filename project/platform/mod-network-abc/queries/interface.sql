SELECT asset_id, name, status, speed, vlan, collected_at
FROM abc_interface
WHERE asset_id = :asset_id
ORDER BY name;
