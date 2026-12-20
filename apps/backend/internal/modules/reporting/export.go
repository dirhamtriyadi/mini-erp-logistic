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
		"Kunjungan": {{"ID kunjungan", "Antrian", "Nopol", "Supir", "No HP", "Ekspedisi", "Status", "Daftar (WIB)", "Kosong (kg)", "Isi (kg)", "Netto (kg)", "Timbang (WIB)", "Petugas timbang ID", "Keluar (WIB)", "Satpam ID", "Nama satpam"}},
		"Muatan":    {{"ID kunjungan", "Antrian", "Nopol", "ID muatan", "Kode barang", "Nama barang", "Qty", "Satuan", "Dibuat (WIB)", "Diperbarui (WIB)"}},
		"Revisi":    {{"ID kunjungan", "Antrian", "ID revisi", "ID muatan", "Barang", "Satuan", "Qty lama", "Qty baru", "Petugas ID", "Nama petugas", "Alasan", "Tanggal (WIB)"}},
		"Riwayat":   {{"ID kunjungan", "Antrian", "ID aktivitas", "Aktor", "Aktivitas", "Tanggal (WIB)"}},
	}
	date := func(t time.Time) string { return t.In(loc).Format("2006-01-02 15:04:05") }
	queues := map[string]string{}
	for _, v := range rows {
		queues[v.ID] = v.QueueNumber
		line := []any{v.ID, v.QueueNumber, v.Vehicle.Plate, v.DriverName, v.Phone, v.Expedition.Name, v.Status, date(v.CreatedAt), "", "", "", "", "", "", "", ""}
		if w := v.Weighing; w != nil {
			line[8], line[9], line[10], line[11], line[12] = w.EmptyWeight, w.LoadedWeight, w.NetWeight, date(w.CreatedAt), w.UserID
		}
		if g := v.GateOut; g != nil {
			line[13], line[14], line[15] = date(g.CreatedAt), g.UserID, g.UserName
		}
		data["Kunjungan"] = append(data["Kunjungan"], line)
		for _, l := range v.Loads {
			data["Muatan"] = append(data["Muatan"], []any{v.ID, v.QueueNumber, v.Vehicle.Plate, l.ID, l.Item.Code, l.Item.Name, l.Qty, l.Unit, date(l.CreatedAt), date(l.UpdatedAt)})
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
		if err := f.SetColWidth(name, "A", "P", 22); err != nil {
			return nil, err
		}
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
