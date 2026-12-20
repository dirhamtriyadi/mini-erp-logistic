-- Cancellation decisions belong to security guards. Preserve custom role and
-- direct-user grants; administrators can explicitly assign those through RBAC.
DELETE FROM role_permissions rp USING roles r, permissions p
WHERE rp.role_id=r.id AND rp.permission_id=p.id
AND r.name IN ('admin','gudang','timbang')
AND p.key IN ('visits.cancel.request','visits.cancel.confirm_empty','visits.cancel.approve','visits.cancel.waive_weighing');

INSERT INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r CROSS JOIN permissions p
WHERE r.name='satpam'
AND p.key IN ('visits.cancel.request','visits.cancel.confirm_empty','visits.cancel.approve','visits.cancel.waive_weighing')
ON CONFLICT DO NOTHING;
