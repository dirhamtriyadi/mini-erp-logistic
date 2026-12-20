ALTER TABLE cancellations ADD COLUMN cancelled_by BIGINT REFERENCES users(id);
ALTER TABLE cancellations ADD COLUMN canceller_name TEXT NOT NULL DEFAULT '';
ALTER TABLE cancellations ADD COLUMN cancelled_at TIMESTAMPTZ;
-- Preserve the recorded decision on completed legacy approvals. Pending legacy
-- requests remain pending until a guard confirms cancellation in the new form.
UPDATE cancellations SET cancelled_by=approved_by,canceller_name=approver_name,cancelled_at=approved_at WHERE approved_at IS NOT NULL;
UPDATE permissions SET name='Batalkan muat langsung' WHERE key='visits.cancel.request';
UPDATE permissions SET name='Konfirmasi kosong terpisah (legacy, tidak digunakan)' WHERE key='visits.cancel.confirm_empty';
UPDATE permissions SET name='Persetujuan batal muat (legacy, tidak digunakan)' WHERE key='visits.cancel.approve';
DELETE FROM role_permissions rp USING roles r,permissions p WHERE rp.role_id=r.id AND rp.permission_id=p.id AND r.name IN ('admin','gudang','timbang','satpam') AND p.key IN ('visits.cancel.confirm_empty','visits.cancel.approve');
