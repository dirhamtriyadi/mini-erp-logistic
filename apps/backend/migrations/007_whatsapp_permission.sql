INSERT INTO permissions(key,name) VALUES ('whatsapp.manage','Kelola koneksi WhatsApp OTP') ON CONFLICT (key) DO NOTHING;
-- Upgrade the seeded administrator role only if it still manages application access.
-- Runtime guards use permissions, never the role name.
INSERT INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r CROSS JOIN permissions p
WHERE r.name='admin' AND p.key='whatsapp.manage' AND EXISTS
 (SELECT 1 FROM role_permissions rp JOIN permissions old ON old.id=rp.permission_id WHERE rp.role_id=r.id AND old.key='access.manage')
ON CONFLICT DO NOTHING;
