package reporting

import (
	"bytes"
	"github.com/xuri/excelize/v2"
	"mini-erp/backend/internal/modules/catalog"
	"mini-erp/backend/internal/modules/visits"
	"testing"
	"time"
)

func TestWorkbookIncludesLoadsRevisionsAndEvents(t *testing.T) {
	now := time.Date(2026, 12, 19, 3, 0, 0, 0, time.UTC)
	loc := time.FixedZone("WIB", 7*3600)
	rows := []visits.Visit{{ID: "visit-1", QueueNumber: "A001", Vehicle: visits.Vehicle{Plate: "B1234ZZ"}, DriverName: "Ahmad", CreatedAt: now, Status: visits.WaitingExit, Loads: []visits.Load{{ID: 1, Item: catalog.Item{Code: "A", Name: "=1+1"}, Qty: 110, Unit: "Karton", CreatedAt: now, UpdatedAt: now}}, Weighing: &visits.Weighing{EmptyWeight: 4000, LoadedWeight: 6000, NetWeight: 2000, CreatedAt: now}}}
	revisions := []ReportRevision{{LoadRevision: visits.LoadRevision{ID: 1, LoadID: 1, OldQty: 100, NewQty: 110, UserID: 2, Reason: "Koreksi hitung", CreatedAt: now}, VisitID: "visit-1", ItemName: "=1+1", Unit: "Karton", UserName: "Petugas"}}
	content, err := buildWorkbook(rows, revisions, []visits.Audit{{VisitID: "visit-1", Action: visits.WaitingExit, CreatedAt: now}}, loc)
	if err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(content))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if len(f.GetSheetList()) != 4 {
		t.Fatal("missing report sheets")
	}
	for _, check := range []struct{ sheet, cell, value string }{{"Kunjungan", "H2", "2026-12-19 10:00:00"}, {"Kunjungan", "K2", "2000"}, {"Muatan", "F2", "=1+1"}, {"Muatan", "G2", "110"}, {"Revisi", "G2", "100"}, {"Revisi", "H2", "110"}, {"Riwayat", "E2", "waiting_exit"}} {
		value, err := f.GetCellValue(check.sheet, check.cell)
		if err != nil || value != check.value {
			t.Fatalf("%s!%s: got %q, err %v", check.sheet, check.cell, value, err)
		}
	}
	formula, err := f.GetCellFormula("Muatan", "F2")
	if err != nil || formula != "" {
		t.Fatal("item name interpreted as spreadsheet formula")
	}
}
