ALTER TABLE vehicles ADD COLUMN deleted_at TIMESTAMPTZ;
ALTER TABLE vehicles ADD COLUMN change_reason TEXT NOT NULL DEFAULT '';
ALTER TABLE visits ADD COLUMN deleted_at TIMESTAMPTZ;
ALTER TABLE visits ADD COLUMN change_reason TEXT NOT NULL DEFAULT '';
CREATE INDEX vehicles_deleted_at ON vehicles(deleted_at);
CREATE INDEX visits_deleted_at ON visits(deleted_at);
DROP INDEX one_active_visit_per_vehicle;
CREATE UNIQUE INDEX one_active_visit_per_vehicle ON visits(vehicle_id) WHERE status <> 'exited' AND deleted_at IS NULL;
-- Immutable history keeps the original identifiers even after operational records
-- are purged. Never cascade-delete audit, revisions, or returned-load evidence.
ALTER TABLE audits DROP CONSTRAINT audits_visit_id_fkey;
ALTER TABLE load_revisions DROP CONSTRAINT load_revisions_load_id_fkey;
ALTER TABLE load_returns DROP CONSTRAINT load_returns_load_id_fkey;
ALTER TABLE load_returns DROP CONSTRAINT load_returns_cancellation_id_fkey;
-- Retain referential validation for new history while allowing parent purges.
CREATE FUNCTION validate_history_parent() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF TG_TABLE_NAME='audits' THEN
  PERFORM id FROM visits WHERE id=NEW.visit_id FOR KEY SHARE;
 ELSIF TG_TABLE_NAME='load_revisions' THEN
  PERFORM id FROM loads WHERE id=NEW.load_id FOR KEY SHARE;
 ELSE
  PERFORM id FROM cancellations WHERE id=NEW.cancellation_id FOR KEY SHARE;
  IF NOT FOUND THEN RAISE EXCEPTION 'cancellation missing' USING ERRCODE='23503'; END IF;
  PERFORM id FROM loads WHERE id=NEW.load_id FOR KEY SHARE;
 END IF;
 IF NOT FOUND THEN RAISE EXCEPTION 'history parent missing' USING ERRCODE='23503'; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER validate_audit_parent BEFORE INSERT ON audits FOR EACH ROW EXECUTE FUNCTION validate_history_parent();
CREATE TRIGGER validate_revision_parent BEFORE INSERT ON load_revisions FOR EACH ROW EXECUTE FUNCTION validate_history_parent();
CREATE TRIGGER validate_return_parent BEFORE INSERT ON load_returns FOR EACH ROW EXECUTE FUNCTION validate_history_parent();
INSERT INTO permissions(key,name) VALUES
 ('vehicles.update','Edit identitas kendaraan'),('vehicles.delete','Hapus kendaraan ke Sampah'),('vehicles.restore','Pulihkan kendaraan'),('vehicles.purge','Hapus permanen kendaraan'),
 ('visits.update','Koreksi identitas transaksi operasional'),('visits.delete','Hapus operasional ke Sampah'),('visits.restore','Pulihkan operasional'),('visits.purge','Hapus permanen operasional') ON CONFLICT(key) DO NOTHING;
INSERT INTO role_permissions(role_id,permission_id) SELECT r.id,p.id FROM roles r CROSS JOIN permissions p WHERE r.name='admin' AND p.key IN ('vehicles.update','vehicles.delete','vehicles.restore','vehicles.purge','visits.update','visits.delete','visits.restore','visits.purge') ON CONFLICT DO NOTHING;
