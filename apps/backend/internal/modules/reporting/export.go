package reporting

import (
	"github.com/xuri/excelize/v2"
	"mini-erp/backend/internal/modules/visits"
	"time"
)

type ReportRevision struct {
	visits.LoadRevision
	VisitID  string
	ItemName string
	Unit     string
	UserName string
}

// Each load/revision/event gets its own row, keeping multi-item visits lossless.
func buildWorkbook(rows []visits.Visit, revisions []ReportRevision, events []visits.Audit, loc *time.Location) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	if err := f.SetSheetName("Sheet1", "Kunjungan"); err != nil {
		return nil, err
	}
	for _, name := range []string{"Muatan", "Revisi", "Riwayat"} {
		if _, err := f.NewSheet(name); err != nil {
			return nil, err
		}
	}
	data := map[string][][]any{
		"Kunjungan": {{"ID kunjungan", "Antrian", "Nopol", "Supir", "No HP", "Ekspedisi", "Status", "Daftar (WIB)", "Kosong (kg)", "Isi (kg)", "Netto (kg)", "Timbang (WIB)", "Petugas timbang ID", "Keluar (WIB)", "Satpam ID", "Nama satpam", "Hasil kunjungan", "Masuk (WIB)", "Satpam masuk", "Alasan batal", "Pengaju", "Pengajuan (WIB)", "Konfirmasi kosong", "Petugas pemeriksaan", "Catatan pemeriksaan", "Persetujuan lama (WIB)", "Penyetuju lama", "Catatan persetujuan lama", "Pengecualian timbang", "Timbang kosong batal (kg)", "Petugas timbang batal", "Timbang batal (WIB)", "Batal (WIB)", "Petugas pembatal", "Petugas pembatal ID", "Netto seharusnya (kg)", "Selisih netto (kg)", "Perbandingan netto", "Muatan tanpa acuan", "Timbang kosong (WIB)", "Petugas timbang kosong ID", "Timbang isi (WIB)", "Petugas timbang isi ID"}},
		"Muatan":    {{"ID kunjungan", "Antrian", "Nopol", "ID muatan", "Kode barang", "Nama barang", "Qty", "Satuan", "Dibuat (WIB)", "Diperbarui (WIB)", "Qty dikembalikan", "Qty keluar", "Berat acuan per satuan (kg)"}},
		"Revisi":    {{"ID kunjungan", "Antrian", "ID revisi", "ID muatan", "Barang", "Satuan", "Qty lama", "Qty baru", "Petugas ID", "Nama petugas", "Alasan", "Tanggal (WIB)"}},
		"Riwayat":   {{"ID kunjungan", "Antrian", "ID aktivitas", "Aktor", "Aktivitas", "Tanggal (WIB)"}},
	}
	date := func(t time.Time) string { return t.In(loc).Format("2006-01-02 15:04:05") }
	queues := map[string]string{}
	for _, v := range rows {
		queues[v.ID] = v.QueueNumber
		line := []any{v.ID, v.QueueNumber, visits.FormatPlate(v.Vehicle.Plate), v.DriverName, v.Phone, v.Expedition.Name, v.Status, date(v.CreatedAt), "", "", "", "", "", "", "", ""}
		if w := v.Weighing; w != nil {
			line[8], line[9], line[10] = optional(w.EmptyWeight), optional(w.LoadedWeight), optional(w.NetWeight)
			if w.LoadedWeight != nil {
				at := w.CreatedAt
				if w.LoadedWeighedAt != nil {
					at = *w.LoadedWeighedAt
				}
				line[11], line[12] = date(at), w.UserID
			}
		}
		if g := v.GateOut; g != nil {
			line[13], line[14], line[15] = date(g.CreatedAt), g.UserID, g.UserName
		}
		extra := make([]any, 19)
		extra[0] = v.Outcome
		if g := v.GateEntry; g != nil {
			extra[1], extra[2] = date(g.CreatedAt), g.UserName
		}
		returned := map[uint]float64{}
		if c := v.Cancellation; c != nil {
			if c.CancelledAt != nil {
				extra[16], extra[17] = date(*c.CancelledAt), c.CancellerName
				if c.CancelledBy != nil {
					extra[18] = *c.CancelledBy
				}
			}
			extra[3], extra[4], extra[5] = c.Reason, c.RequesterName, date(c.CreatedAt)
			if c.EmptyConfirmedAt != nil {
				extra[6], extra[7], extra[8] = date(*c.EmptyConfirmedAt), c.EmptyConfirmerName, c.EmptyNote
			}
			if c.ApprovedAt != nil {
				extra[9], extra[10], extra[11], extra[12] = date(*c.ApprovedAt), c.ApproverName, c.ApprovalNote, c.WaiveWeighing
			}
			if c.WeighedAt != nil && c.EmptyWeight != nil {
				extra[13], extra[14], extra[15] = *c.EmptyWeight, c.WeigherName, date(*c.WeighedAt)
			}
			for _, r := range c.Returns {
				returned[r.LoadID] = r.Qty
			}
		}
		line = append(line, extra...)
		comparison := visits.CompareWeight(v)
		var expected, difference any
		if comparison.ExpectedNetWeight != nil {
			expected = *comparison.ExpectedNetWeight
		}
		if comparison.Difference != nil {
			difference = *comparison.Difference
		}
		line = append(line, expected, difference, map[string]string{"equal": "Sesuai", "over": "Lebih", "under": "Kurang", "missing_reference": "Acuan belum lengkap", "not_weighed": "Belum ditimbang", "missing_empty": "Berat kosong belum ada", "no_loads": "Belum ada muatan", "cancelled": "Batal"}[comparison.Status], comparison.MissingReferenceCount)
		steps := []any{"", "", "", ""}
		if w := v.Weighing; w != nil {
			if w.EmptyWeighedAt != nil {
				steps[0], steps[1] = date(*w.EmptyWeighedAt), optional(w.EmptyWeighedBy)
			}
			if w.LoadedWeighedAt != nil {
				steps[2], steps[3] = date(*w.LoadedWeighedAt), optional(w.LoadedWeighedBy)
			}
		}
		line = append(line, steps...)
		data["Kunjungan"] = append(data["Kunjungan"], line)
		for _, l := range v.Loads {
			var weight any
			if l.UnitWeightKG != nil {
				weight = *l.UnitWeightKG
			}
			data["Muatan"] = append(data["Muatan"], []any{v.ID, v.QueueNumber, visits.FormatPlate(v.Vehicle.Plate), l.ID, l.Item.Code, l.Item.Name, l.Qty, l.Unit, date(l.CreatedAt), date(l.UpdatedAt), returned[l.ID], shipped(v, l, returned[l.ID]), weight})
		}
	}
	for _, r := range revisions {
		data["Revisi"] = append(data["Revisi"], []any{r.VisitID, queues[r.VisitID], r.ID, r.LoadID, r.ItemName, r.Unit, r.OldQty, r.NewQty, r.UserID, r.UserName, r.Reason, date(r.CreatedAt)})
	}
	for _, e := range events {
		data["Riwayat"] = append(data["Riwayat"], []any{e.VisitID, queues[e.VisitID], e.ID, e.Actor, e.Action, date(e.CreatedAt)})
	}
	for _, name := range []string{"Kunjungan", "Muatan", "Revisi", "Riwayat"} {
		for i, row := range data[name] {
			cell, err := excelize.CoordinatesToCellName(1, i+1)
			if err != nil {
				return nil, err
			}
			// SetSheetRow writes strings as cell values, never as formulas.
			if err = f.SetSheetRow(name, cell, &row); err != nil {
				return nil, err
			}
		}
		if err := f.SetColWidth(name, "A", "AQ", 22); err != nil {
			return nil, err
		}
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// optional renders a missing value as an empty cell.
func optional[T any](value *T) any {
	if value == nil {
		return ""
	}
	return *value
}

func shipped(v visits.Visit, l visits.Load, returned float64) float64 {
	if v.Status != visits.Exited || v.Outcome == "cancelled" {
		return 0
	}
	return l.Qty - returned
}
