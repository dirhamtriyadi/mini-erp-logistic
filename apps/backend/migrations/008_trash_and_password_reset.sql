ALTER TABLE roles ADD COLUMN deleted_at TIMESTAMPTZ;
ALTER TABLE items ADD COLUMN deleted_at TIMESTAMPTZ;
ALTER TABLE expeditions ADD COLUMN deleted_at TIMESTAMPTZ;
CREATE INDEX roles_deleted_at ON roles(deleted_at);
CREATE INDEX items_deleted_at ON items(deleted_at);
CREATE INDEX expeditions_deleted_at ON expeditions(deleted_at);
INSERT INTO permissions(key,name) VALUES
 ('users.reset_password','Reset password pengguna'),
 ('trash.read','Lihat sampah'), ('trash.restore','Pulihkan sampah'), ('trash.purge','Hapus permanen sampah')
 ON CONFLICT(key) DO NOTHING;
INSERT INTO role_permissions(role_id,permission_id)
 SELECT r.id,p.id FROM roles r CROSS JOIN permissions p
 WHERE r.name='admin' AND r.deleted_at IS NULL
 AND p.key IN ('users.reset_password','trash.read','trash.restore','trash.purge')
 AND EXISTS (SELECT 1 FROM role_permissions rp JOIN permissions ap ON ap.id=rp.permission_id WHERE rp.role_id=r.id AND ap.key='access.manage')
 ON CONFLICT DO NOTHING;
