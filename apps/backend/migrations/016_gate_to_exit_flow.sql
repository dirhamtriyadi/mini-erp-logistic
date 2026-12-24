-- Two-step weighing: the empty weighing is optional and recorded separately.
-- Existing CHECK and UNIQUE(visit_id) constraints stay; CHECKs pass on NULL.
ALTER TABLE weighings ALTER COLUMN empty_weight DROP NOT NULL;
ALTER TABLE weighings ALTER COLUMN loaded_weight DROP NOT NULL;
ALTER TABLE weighings ALTER COLUMN net_weight DROP NOT NULL;
ALTER TABLE weighings ADD COLUMN empty_weighed_by BIGINT REFERENCES users(id);
ALTER TABLE weighings ADD COLUMN empty_weighed_at TIMESTAMPTZ;
ALTER TABLE weighings ADD COLUMN loaded_weighed_by BIGINT REFERENCES users(id);
ALTER TABLE weighings ADD COLUMN loaded_weighed_at TIMESTAMPTZ;
UPDATE weighings SET empty_weighed_by=user_id,empty_weighed_at=created_at,loaded_weighed_by=user_id,loaded_weighed_at=created_at;

CREATE TABLE vehicle_types (
 id BIGSERIAL PRIMARY KEY,name TEXT NOT NULL UNIQUE,active BOOLEAN NOT NULL DEFAULT true,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),deleted_at TIMESTAMPTZ
);
CREATE INDEX vehicle_types_deleted_at ON vehicle_types(deleted_at);
CREATE TRIGGER prevent_unlogged_truncate BEFORE TRUNCATE ON vehicle_types FOR EACH STATEMENT EXECUTE FUNCTION reject_audit_mutation();
CREATE TRIGGER record_activity AFTER INSERT OR UPDATE OR DELETE ON vehicle_types FOR EACH ROW EXECUTE FUNCTION capture_activity_change();
ALTER TABLE visits ADD COLUMN vehicle_type_id BIGINT REFERENCES vehicle_types(id);
ALTER TABLE visits ADD COLUMN vehicle_type_name_at_load TEXT NOT NULL DEFAULT '';

INSERT INTO permissions(key,name) VALUES
 ('vehicle_types.read','Lihat tipe mobil'),('vehicle_types.manage','Kelola tipe mobil') ON CONFLICT(key) DO NOTHING;

-- "Muat selesai" moves from the warehouse to the checker. The checker role is
-- created only on upgrades; empty installations receive it from the seeders.
-- A pre-existing custom role named checker is left untouched.
WITH created AS (
 INSERT INTO roles(name) SELECT 'checker' WHERE EXISTS (SELECT 1 FROM roles) ON CONFLICT(name) DO NOTHING RETURNING id
)
INSERT INTO role_permissions(role_id,permission_id)
SELECT created.id,p.id FROM created CROSS JOIN permissions p
WHERE p.key IN ('vehicles.read','items.read','expeditions.read','visits.read','loads.complete','vehicle_types.read');

INSERT INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r CROSS JOIN permissions p WHERE
 (r.name='admin' AND p.key IN ('vehicle_types.read','vehicle_types.manage')) OR
 (r.name IN ('gudang','timbang','satpam') AND p.key='vehicle_types.read') ON CONFLICT DO NOTHING;

DELETE FROM role_permissions rp USING roles r,permissions p
WHERE rp.role_id=r.id AND rp.permission_id=p.id AND r.name='gudang' AND p.key='loads.complete';
