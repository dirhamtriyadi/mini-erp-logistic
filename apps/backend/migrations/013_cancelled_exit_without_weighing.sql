-- Empty vehicles cancelled by the guard may exit without weighing or a waiver.
-- Keep historical weight/waiver records intact.
UPDATE permissions SET name='Pengecualian timbang batal (legacy, tidak digunakan)' WHERE key='visits.cancel.waive_weighing';
DELETE FROM role_permissions rp USING roles r, permissions p WHERE rp.role_id=r.id AND rp.permission_id=p.id AND r.name IN ('admin','gudang','timbang','satpam') AND p.key='visits.cancel.waive_weighing';
