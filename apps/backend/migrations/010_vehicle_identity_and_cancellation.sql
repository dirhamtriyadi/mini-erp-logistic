ALTER TABLE vehicles ADD COLUMN qr_code UUID NOT NULL DEFAULT gen_random_uuid();
CREATE UNIQUE INDEX vehicles_qr_code_unique ON vehicles(qr_code);
ALTER TABLE vehicles ADD COLUMN driver_name TEXT NOT NULL DEFAULT '';
ALTER TABLE vehicles ADD COLUMN phone TEXT NOT NULL DEFAULT '';
ALTER TABLE vehicles ADD COLUMN expedition_id BIGINT REFERENCES expeditions(id);
ALTER TABLE vehicles ADD COLUMN driver_session_id UUID REFERENCES driver_sessions(id);
ALTER TABLE vehicles ADD COLUMN created_at TIMESTAMPTZ NOT NULL DEFAULT now();
UPDATE vehicles v SET driver_name=x.driver_name,phone=x.phone,expedition_id=x.expedition_id,driver_session_id=x.driver_session_id
FROM (SELECT DISTINCT ON(vehicle_id) vehicle_id,driver_name,phone,expedition_id,driver_session_id FROM visits ORDER BY vehicle_id,created_at DESC,id DESC) x WHERE v.id=x.vehicle_id;
ALTER TABLE visits ADD COLUMN plate_at_entry TEXT NOT NULL DEFAULT '';
ALTER TABLE visits ADD COLUMN expedition_name_at_entry TEXT NOT NULL DEFAULT '';
ALTER TABLE visits ADD COLUMN outcome TEXT NOT NULL DEFAULT '' CHECK(outcome IN ('','completed','cancelled'));
UPDATE visits SET plate_at_entry=v.plate,expedition_name_at_entry=e.name,outcome=CASE WHEN visits.status='exited' THEN 'completed' ELSE '' END FROM vehicles v,expeditions e WHERE visits.vehicle_id=v.id AND visits.expedition_id=e.id;
ALTER TABLE visits DROP CONSTRAINT visits_status_check;
ALTER TABLE visits ADD CONSTRAINT visits_status_check CHECK(status IN ('registered','queued','loading','loaded','weighed','waiting_exit','cancel_requested','cancelled_waiting_exit','exited'));
CREATE INDEX visits_vehicle_history ON visits(vehicle_id,created_at DESC,id DESC);
CREATE TABLE gate_entries (
 id BIGSERIAL PRIMARY KEY,visit_id UUID NOT NULL UNIQUE REFERENCES visits(id),user_id BIGINT NOT NULL REFERENCES users(id),user_name TEXT NOT NULL,created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
ALTER TABLE gate_outs ADD COLUMN mode TEXT NOT NULL DEFAULT 'normal' CHECK(mode IN ('normal','cancelled'));
CREATE TABLE cancellations (
 id BIGSERIAL PRIMARY KEY,visit_id UUID NOT NULL UNIQUE REFERENCES visits(id),reason TEXT NOT NULL CHECK(length(trim(reason))>0),from_status TEXT NOT NULL,
 requested_by BIGINT NOT NULL REFERENCES users(id),requester_name TEXT NOT NULL,created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 empty_confirmed_by BIGINT REFERENCES users(id),empty_confirmer_name TEXT NOT NULL DEFAULT '',empty_confirmed_at TIMESTAMPTZ,empty_note TEXT NOT NULL DEFAULT '',
 approved_by BIGINT REFERENCES users(id),approver_name TEXT NOT NULL DEFAULT '',approved_at TIMESTAMPTZ,approval_note TEXT NOT NULL DEFAULT '',waive_weighing BOOLEAN NOT NULL DEFAULT false,
 empty_weight NUMERIC(14,3) CHECK(empty_weight>0),weighed_by BIGINT REFERENCES users(id),weigher_name TEXT NOT NULL DEFAULT '',weighed_at TIMESTAMPTZ
);
CREATE TABLE load_returns (
 id BIGSERIAL PRIMARY KEY,cancellation_id BIGINT NOT NULL REFERENCES cancellations(id),load_id BIGINT NOT NULL UNIQUE REFERENCES loads(id),qty NUMERIC(14,3) NOT NULL CHECK(qty>0),user_id BIGINT NOT NULL REFERENCES users(id),created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
DO $$ DECLARE t TEXT; BEGIN
 FOREACH t IN ARRAY ARRAY['gate_entries','cancellations','load_returns'] LOOP
 EXECUTE format('CREATE TRIGGER prevent_unlogged_truncate BEFORE TRUNCATE ON %I FOR EACH STATEMENT EXECUTE FUNCTION reject_audit_mutation()',t);
 EXECUTE format('CREATE TRIGGER record_activity AFTER INSERT OR UPDATE OR DELETE ON %I FOR EACH ROW EXECUTE FUNCTION capture_activity_change()',t);
 END LOOP;
END $$;
CREATE TRIGGER immutable_load_returns BEFORE UPDATE OR DELETE ON load_returns FOR EACH ROW EXECUTE FUNCTION reject_audit_mutation();
INSERT INTO permissions(key,name) VALUES
 ('vehicles.read','Lihat identitas kendaraan'),('vehicles.manage','Kelola identitas kendaraan'),('gate_in.create','Konfirmasi kendaraan masuk'),
 ('visits.cancel.request','Ajukan batal muat'),('visits.cancel.confirm_empty','Konfirmasi kosong dan pengembalian muatan'),('visits.cancel.approve','Setujui batal muat'),('visits.cancel.waive_weighing','Setujui pengecualian timbang batal muat') ON CONFLICT(key) DO NOTHING;
-- Upgrade the existing built-in roles; runtime authorization still uses permissions.
INSERT INTO role_permissions(role_id,permission_id) SELECT r.id,p.id FROM roles r CROSS JOIN permissions p WHERE
 (r.name='admin' AND p.key IN ('vehicles.read','vehicles.manage','gate_in.create','visits.cancel.request','visits.cancel.confirm_empty','visits.cancel.approve','visits.cancel.waive_weighing')) OR
 (r.name='satpam' AND p.key IN ('vehicles.read','vehicles.manage','gate_in.create','visits.cancel.request')) OR
 (r.name='gudang' AND p.key IN ('vehicles.read','visits.cancel.request','visits.cancel.confirm_empty')) OR
 (r.name='timbang' AND p.key='vehicles.read') ON CONFLICT DO NOTHING;

UPDATE permissions SET name='Daftar identitas kendaraan' WHERE key='visits.create';
