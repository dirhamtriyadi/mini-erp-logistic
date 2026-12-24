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
	rows := []visits.Visit{{ID: "visit-1", QueueNumber: "A001", Vehicle: visits.Vehicle{Plate: "B1234ZZ"}, DriverName: "Ahmad", CreatedAt: now, Status: visits.WaitingExit, Loads: []visits.Load{{ID: 1, Item: catalog.Item{Code: "A", Name: "=1+1"}, Qty: 110, Unit: "Karton", CreatedAt: now, UpdatedAt: now}}, Weighing: &visits.Weighing{EmptyWeight: number(4000), LoadedWeight: number(6000), NetWeight: number(2000), CreatedAt: now}}}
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
	for _, check := range []struct{ sheet, cell, value string }{{"Kunjungan", "C2", "B-1234-ZZ"}, {"Muatan", "C2", "B-1234-ZZ"}, {"Kunjungan", "H2", "2026-12-19 10:00:00"}, {"Kunjungan", "K2", "2000"}, {"Muatan", "F2", "=1+1"}, {"Muatan", "G2", "110"}, {"Revisi", "G2", "100"}, {"Revisi", "H2", "110"}, {"Riwayat", "E2", "waiting_exit"}} {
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

func TestCancelledWorkbookKeepsOriginalAndReturnedQuantities(t *testing.T) {
	now := time.Date(2026, 12, 20, 3, 0, 0, 0, time.UTC)
	weight := 4000.0
	actor := uint(7)
	rows := []visits.Visit{{ID: "cancelled", QueueNumber: "A001", Status: visits.Exited, Outcome: "cancelled", CreatedAt: now, Vehicle: visits.Vehicle{Plate: "B1234ZZ"}, GateEntry: &visits.GateEntry{UserName: "Satpam masuk", CreatedAt: now}, Cancellation: &visits.Cancellation{Reason: "Pesanan batal", CancelledAt: &now, CancelledBy: &actor, CancellerName: "Satpam pembatal", RequesterName: "Pengaju", CreatedAt: now, EmptyConfirmedAt: &now, EmptyConfirmerName: "Gudang", ApprovedAt: &now, ApproverName: "Penyetuju", WeighedAt: &now, EmptyWeight: &weight, Returns: []visits.LoadReturn{{LoadID: 1, Qty: 100}}}, Loads: []visits.Load{{ID: 1, Qty: 100, Unit: "Karton", CreatedAt: now, UpdatedAt: now}}}}
	data, err := buildWorkbook(rows, nil, nil, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, check := range []struct{ sheet, cell, want string }{{"Kunjungan", "Q2", "cancelled"}, {"Kunjungan", "S2", "Satpam masuk"}, {"Kunjungan", "T2", "Pesanan batal"}, {"Kunjungan", "AD2", "4000"}, {"Kunjungan", "AG2", "2026-12-20 03:00:00"}, {"Kunjungan", "AH2", "Satpam pembatal"}, {"Kunjungan", "AI2", "7"}, {"Muatan", "G2", "100"}, {"Muatan", "K2", "100"}, {"Muatan", "L2", "0"}} {
		got, err := f.GetCellValue(check.sheet, check.cell)
		if err != nil || got != check.want {
			t.Fatalf("%s %s got=%s want=%s err=%v", check.sheet, check.cell, got, check.want, err)
		}
	}
}

func TestWorkbookWeightComparison(t *testing.T) {
	weight := 12.5
	rows := []visits.Visit{{ID: "weight", Loads: []visits.Load{{Qty: 100, UnitWeightKG: &weight}}, Weighing: &visits.Weighing{NetWeight: number(1270)}}, {ID: "missing", Loads: []visits.Load{{Qty: 100}}, Weighing: &visits.Weighing{NetWeight: number(1270)}}}
	data, err := buildWorkbook(rows, nil, nil, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, c := range []struct{ sheet, cell, want string }{{"Kunjungan", "AJ2", "1250"}, {"Kunjungan", "AK2", "20"}, {"Kunjungan", "AL2", "Lebih"}, {"Muatan", "M2", "12.5"}, {"Kunjungan", "AJ3", ""}, {"Kunjungan", "AK3", ""}, {"Kunjungan", "AL3", "Acuan belum lengkap"}} {
		got, err := f.GetCellValue(c.sheet, c.cell)
		if err != nil || got != c.want {
			t.Fatalf("%s %s got %q want %q %v", c.sheet, c.cell, got, c.want, err)
		}
	}
}

func number(n float64) *float64 { return &n }

func TestWorkbookPartialWeighings(t *testing.T) {
	now := time.Date(2026, 12, 24, 3, 0, 0, 0, time.UTC)
	later := now.Add(time.Hour)
	first, second := uint(3), uint(4)
	load := []visits.Load{{Qty: 1, UnitWeightKG: number(5)}}
	rows := []visits.Visit{
		{ID: "empty", Loads: load, Weighing: &visits.Weighing{EmptyWeight: number(4000), EmptyWeighedBy: &first, EmptyWeighedAt: &now, UserID: first, CreatedAt: now}},
		{ID: "skipped", Loads: load, Weighing: &visits.Weighing{LoadedWeight: number(6000), LoadedWeighedBy: &second, LoadedWeighedAt: &later, UserID: second, CreatedAt: later}},
	}
	data, err := buildWorkbook(rows, nil, nil, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenReader(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, c := range []struct{ cell, want string }{{"I2", "4000"}, {"J2", ""}, {"K2", ""}, {"L2", ""}, {"M2", ""}, {"AN2", "2026-12-24 03:00:00"}, {"AO2", "3"}, {"AP2", ""}, {"I3", ""}, {"J3", "6000"}, {"K3", ""}, {"L3", "2026-12-24 04:00:00"}, {"M3", "4"}, {"AL3", "Berat kosong belum ada"}, {"AN3", ""}, {"AP3", "2026-12-24 04:00:00"}, {"AQ3", "4"}} {
		got, err := f.GetCellValue("Kunjungan", c.cell)
		if err != nil || got != c.want {
			t.Fatalf("%s got %q want %q %v", c.cell, got, c.want, err)
		}
	}
}
