-- BMC feature queries; tables are owned by mod-server-bmc/db.
SELECT asset_id, ip, vendor, model, serial, collected_at
FROM bmc_record
WHERE asset_id = :asset_id OR serial = :serial;
