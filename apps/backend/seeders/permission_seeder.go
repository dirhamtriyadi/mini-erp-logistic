package seeders

import (
	"mini-erp/backend/internal/modules/identity"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// PermissionSeeder owns the application permission catalog. Add keys alongside
// their endpoint guards; users can only assign existing keys through the API.
func PermissionSeeder(db *gorm.DB) error {
	rows := []identity.Permission{
		{Key: "vehicles.update", Name: "Edit kendaraan"},
		{Key: "vehicles.delete", Name: "Hapus ke Sampah kendaraan"},
		{Key: "vehicles.restore", Name: "Pulihkan kendaraan"},
		{Key: "vehicles.purge", Name: "Hapus permanen kendaraan"},
		{Key: "visits.update", Name: "Edit operasional"},
		{Key: "visits.delete", Name: "Hapus ke Sampah operasional"},
		{Key: "visits.restore", Name: "Pulihkan operasional"},
		{Key: "visits.purge", Name: "Hapus permanen operasional"},
		{Key: "vehicles.read", Name: "Lihat identitas kendaraan"},
		{Key: "vehicles.manage", Name: "Kelola identitas kendaraan"},
		{Key: "gate_in.create", Name: "Konfirmasi kendaraan masuk"},
		{Key: "visits.cancel.request", Name: "Batalkan muat langsung"},
		{Key: "visits.cancel.confirm_empty", Name: "Konfirmasi kosong terpisah (legacy, tidak digunakan)"},
		{Key: "visits.cancel.approve", Name: "Persetujuan batal muat (legacy, tidak digunakan)"},
		{Key: "visits.cancel.waive_weighing", Name: "Pengecualian timbang batal (legacy, tidak digunakan)"},
		{Key: "users.reset_password", Name: "Reset password pengguna"},
		{Key: "trash.read", Name: "Lihat sampah"},
		{Key: "trash.restore", Name: "Pulihkan sampah"},
		{Key: "trash.purge", Name: "Hapus permanen sampah"},
		{Key: "whatsapp.manage", Name: "Kelola koneksi WhatsApp OTP"},
		{Key: "dashboard.read", Name: "Lihat dashboard"},
		{Key: "reports.export", Name: "Ekspor laporan"},
		{Key: "items.read", Name: "Lihat barang"},
		{Key: "items.manage", Name: "Kelola barang"},
		{Key: "vehicle_types.read", Name: "Lihat tipe mobil"},
		{Key: "vehicle_types.manage", Name: "Kelola tipe mobil"},
		{Key: "expeditions.read", Name: "Lihat ekspedisi"},
		{Key: "expeditions.manage", Name: "Kelola ekspedisi"},
		{Key: "visits.read", Name: "Lihat seluruh kunjungan"},
		{Key: "visits.read.own", Name: "Lihat kunjungan sendiri"},
		{Key: "visits.create", Name: "Daftar identitas kendaraan"},
		{Key: "loads.start", Name: "Mulai muat"},
		{Key: "loads.add", Name: "Tambah muatan"},
		{Key: "loads.revise", Name: "Revisi qty"},
		{Key: "loads.complete", Name: "Selesai muat"},
		{Key: "weighings.create", Name: "Simpan timbang"},
		{Key: "gate_out.create", Name: "Catat gate out"},
		{Key: "audit.read", Name: "Lihat audit"},
		{Key: "access.manage", Name: "Kelola user, role, dan permission"},
	}
	return db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "key"}}, DoNothing: true}).Create(&rows).Error
}
