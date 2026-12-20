# Versi dan rilis Mini ERP

Mulai rilis koreksi **v0.3.0**, Mini ERP memakai satu versi project dari `VERSION`. Versi tersebut harus sama pada package root, frontend, package-lock, anotasi dan hasil generate Swagger, serta Android `versionName`. Metadata Swagger menunjukkan versi rilis project; route `/api/v1` tetap menunjukkan kontrak API dan tidak berubah.

Gunakan Conventional Commits. Pilih nomor rilis dari tag dan GitHub Release terakhir: PATCH untuk perbaikan yang kompatibel, MINOR untuk fitur kompatibel, MAJOR untuk perubahan kontrak yang tidak kompatibel. Nomor build yang belum pernah dirilis bukan dasar untuk melompati nomor rilis. Jangan menaikkan versi untuk setiap commit.

Android `versionCode` tetap meningkat secara terpisah. Rilis 0.3.0 memakai kode 8, lebih tinggi daripada build lokal 0.3.0/kode 6 dan 0.4.0/kode 7. Dengan applicationId dan signing key yang sama, kode yang lebih tinggi memungkinkan pembaruan tanpa menurunkan versionCode. APK tetap ditandatangani manual; CI tidak menerbitkan APK release unsigned sebagai aplikasi siap instalasi.

## Audit sebelum koreksi

Pemeriksaan remote tanggal 20 Desember 2026 menemukan:

| Tag / GitHub Release | Commit  | Android dalam kode tag |
| -------------------- | ------- | ---------------------- |
| v0.1.0               | e7067d5 | 0.1.0                  |
| v0.2.0               | fefaeb0 | 0.1.0                  |
| v0.2.1               | 954d08d | 0.2.2                  |
| v0.2.2               | 954d08d | 0.2.2                  |
| v0.2.3               | 69c7fff | 0.2.3                  |

Tag v0.2.0 masih berisi Android 0.1.0. Tag v0.2.1 dan v0.2.2 menunjuk commit yang sama. Tag historis tersebut tidak dipindah atau dihapus. Audit ini memeriksa source tag, bukan mengklaim bahwa isi setiap APK aset lama identik dengan source tersebut.

Sesudah v0.2.3, commit ac4822c menulis Android 0.3.0 dan commit 02e4c19 menulis Android 0.4.0, frontend 0.2.0, serta Swagger 1.1.0. Tidak ada tag atau GitHub Release 0.3.0/0.4.0 pada saat pemeriksaan. Rilis berikutnya dikonsolidasikan menjadi v0.3.0, mencakup seluruh perubahan sejak v0.2.3. Penomoran komponen terpisah sebelumnya dihentikan secara eksplisit.

## Prosedur rilis

1. Periksa remote tags dan GitHub Releases sebelum memilih versi.
2. Perbarui `VERSION`, metadata semua komponen, dan catatan `docs/releases/<versi>.md`. Naikkan Android versionCode jika menghasilkan APK baru.
3. Generate Swagger dengan `make swagger`; jalankan `python3 scripts/check-version.py` dan pemeriksaan perubahan terkait.
4. Commit dengan Conventional Commit, push main, lalu buat tag annotated `v<versi>` pada commit yang sama. Jangan memindah tag yang telah dipublikasikan.
5. Push tag tersebut. CI memvalidasi kesamaan tag/kode dan menjalankan pemeriksaan backend, frontend, dan Android sebelum membuat GitHub Release dari catatan rilis. Release hanya berisi source; APK ditandatangani dan didistribusikan manual.

Push main tetap menjalankan build image dan deployment seperti sebelumnya. Push tag tidak melakukan deployment ulang. Commit image SHA tetap menjadi identitas artefak deployment yang tepat, bukan `latest` yang bisa berubah.
