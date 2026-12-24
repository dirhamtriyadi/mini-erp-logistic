# Berat per satuan dan perbandingan netto

Master Data → Barang memiliki kolom **Berat per satuan (kg)** pada tambah/edit, daftar, detail, dan sorting. Contoh: satuan Karton, berat 12,5 berarti satu karton memiliki berat acuan 12,5 kg. Gunakan berat acuan pada basis yang sama dengan muatan yang ditimbang, termasuk kemasan jika ikut menjadi beban timbang.

Nilai harus positif, kurang dari 100 miliar kg, dengan maksimal tiga angka desimal. Form web menerima koma atau titik desimal. API menggunakan angka JSON `unit_weight_kg` dalam kg. Permission tetap `items.manage`; petugas lain dapat membaca dengan `items.read`.

## Perhitungan

- Netto seharusnya = jumlah seluruh `qty × unit_weight_kg` pada muatan.
- Netto timbang = berat isi − berat kosong.
- Selisih = netto timbang − netto seharusnya.
- Positif: **Lebih**; negatif: **Kurang**; nol: **Sesuai**.

Timbang kosong bersifat opsional. Jika timbang isi disimpan tanpa berat kosong, `net_weight` bernilai `null` dan status perbandingan menjadi `missing_empty` (Excel: **Berat kosong belum ada**); kunjungan tersebut tidak masuk tonase dashboard. Sebelum timbang isi status tetap `not_weighed`, meskipun berat kosong sudah ada. Status yang mungkin: `cancelled`, `no_loads`, `missing_reference`, `not_weighed`, `missing_empty`, `equal`, `over`, `under`.

Contoh 100 karton × 12,5 kg = 1.250 kg. Netto timbang 1.270 kg berarti lebih 20 kg; 1.230 kg berarti kurang 20 kg.

Backend menjumlahkan perkalian desimal secara tepat, kemudian membulatkan total ke 0,001 kg. Tidak ada toleransi tambahan atau tahap ACC baru. Perbandingan bersifat informasi pemeriksaan dan tidak mengubah syarat gate-out normal. Transaksi batal tidak dibandingkan sebagai pengiriman barang normal.

## Acuan historis

Saat muatan ditambahkan, backend menyalin berat per satuan dari master barang ke baris muatan bersama satuannya. Perubahan berat atau satuan pada master berikutnya tidak mengubah acuan muatan tersebut. Revisi qty saat proses muat memakai berat acuan yang sama. Perubahan identitas transaksi juga tidak mengubah berat acuan.

Migration 015 tidak mengisi berat fiktif untuk data lama. Barang lama tampil **Belum diisi**; lengkapi master barang sebelum membuat muatan baru. Muatan yang dibuat tanpa berat acuan tetap ditandai **Acuan belum lengkap**, walaupun master diisi kemudian. Sistem tidak menyimpulkan sesuai/lebih/kurang dari total parsial, tidak memakai 0 sebagai pengganti data yang hilang, dan tidak menyalin berat master baru ke transaksi historis.

Form master barang terbaru mewajibkan berat. Untuk kompatibilitas klien lama, API tetap menerima request yang tidak menyertakan berat; status acuan kemudian ditampilkan secara eksplisit sebagai belum lengkap. Jika API mengganti satuan tanpa mengirim berat baru, berat master dikosongkan agar berat per karton tidak keliru dianggap berat per PCS.

## Tampilan dan laporan

- Web: detail operasional, modal detail, dan pratinjau saat input timbang.
- Android: detail muatan, perbandingan netto, dan pratinjau timbang.
- Excel: kolom netto seharusnya, selisih bertanda, status perbandingan, jumlah muatan tanpa acuan pada sheet Kunjungan; berat per satuan tersimpan pada sheet Muatan. Kolom lama tetap berada pada posisi semula.
- `GET /api/v1/visits/{id}` menyertakan `weight_comparison` dengan `expected_net_weight`, `actual_net_weight`, `difference`, `status`, dan `missing_reference_count`. Nilai yang belum bisa dihitung adalah `null`. Daftar kunjungan tetap ringan; buka detail untuk mendapatkan perbandingan lengkap.

## Rilis

Fitur ini termasuk rilis project **0.3.0**, bersama perubahan sejak rilis terakhir v0.2.3. Versi frontend, API (metadata Swagger), dan Android mengikuti versi project. Android menggunakan versionCode 8. Angka 0.4.0 Android dan 1.1.0 Swagger sebelumnya hanya ada di kode/build, bukan tag atau GitHub Release, dan telah dikoreksi. Lihat [kebijakan versi](versioning.md) dan [catatan rilis 0.3.0](releases/0.3.0.md).

Deploy mencakup migration/backend/frontend; tidak memerlukan variabel environment baru atau seeder ulang. APK release masih harus ditandatangani dengan keystore yang sama sebelum diinstal. Tidak ada emulator yang dijalankan untuk verifikasi.
