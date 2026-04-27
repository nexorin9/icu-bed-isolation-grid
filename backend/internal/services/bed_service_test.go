package services

import (
	"testing"

	"icu-bed-isolation-grid/internal/models"
)

func TestNewBedService(t *testing.T) {
	service := NewBedService()
	if service == nil {
		t.Fatal("NewBedService() returned nil")
	}
}

func TestInitGrid(t *testing.T) {
	service := NewBedService()

	// Test valid grid initialization
	err := service.InitGrid(6, 8)
	if err != nil {
		t.Fatalf("InitGrid(6, 8) failed: %v", err)
	}

	grid := service.GetGrid()
	if grid == nil {
		t.Fatal("GetGrid() returned nil after InitGrid")
	}

	if grid.Rows != 6 || grid.Cols != 8 {
		t.Errorf("Grid dimensions mismatch: got rows=%d, cols=%d, want 6, 8", grid.Rows, grid.Cols)
	}

	// Test total beds
	beds, err := service.GetAllBeds()
	if err != nil {
		t.Fatalf("GetAllBeds() failed: %v", err)
	}

	if len(beds) != 48 {
		t.Errorf("Total beds mismatch: got %d, want 48", len(beds))
	}
}

func TestInitGridInvalid(t *testing.T) {
	service := NewBedService()

	// Test invalid rows
	err := service.InitGrid(0, 8)
	if err == nil {
		t.Error("InitGrid(0, 8) should fail")
	}

	// Test invalid cols
	err = service.InitGrid(6, 0)
	if err == nil {
		t.Error("InitGrid(6, 0) should fail")
	}

	// Test rows > 26
	err = service.InitGrid(27, 8)
	if err == nil {
		t.Error("InitGrid(27, 8) should fail")
	}

	// Test cols > 99
	err = service.InitGrid(6, 100)
	if err == nil {
		t.Error("InitGrid(6, 100) should fail")
	}
}

func TestGetBed(t *testing.T) {
	service := NewBedService()
	service.InitGrid(6, 8)

	// Test valid bed ID
	bed, err := service.GetBed("A01")
	if err != nil {
		t.Fatalf("GetBed(A01) failed: %v", err)
	}

	if bed.ID != "A01" {
		t.Errorf("Bed ID mismatch: got %s, want A01", bed.ID)
	}

	if bed.Row != 0 || bed.Col != 0 {
		t.Errorf("Bed position mismatch: got row=%d, col=%d, want 0, 0", bed.Row, bed.Col)
	}

	// Test invalid bed ID
	_, err = service.GetBed("Z99")
	if err == nil {
		t.Error("GetBed(Z99) should fail for non-existent bed")
	}
}

func TestAssignPatient(t *testing.T) {
	service := NewBedService()
	service.InitGrid(6, 8)

	patient := &models.Patient{
		ID:             "P001",
		Name:           "Test Patient",
		Gender:         "M",
		Age:            45,
		InfectionStatus: models.InfectionConfirmed,
		InfectionTypes: []models.InfectionType{models.InfectionTypeMRSA},
		ImmuneStatus:   models.ImmuneNormal,
	}

	// Test patient assignment
	err := service.AssignPatient("A01", patient)
	if err != nil {
		t.Fatalf("AssignPatient(A01, P001) failed: %v", err)
	}

	// Verify bed status
	bed, _ := service.GetBed("A01")
	if bed.Status != models.BedStatusOccupied {
		t.Errorf("Bed status mismatch: got %s, want occupied", bed.Status)
	}

	if bed.PatientID != "P001" {
		t.Errorf("Bed patient ID mismatch: got %s, want P001", bed.PatientID)
	}

	// Verify patient's current bed
	p, err := service.GetPatient("P001")
	if err != nil {
		t.Fatalf("GetPatient(P001) failed: %v", err)
	}

	if p.CurrentBedID != "A01" {
		t.Errorf("Patient current bed mismatch: got %s, want A01", p.CurrentBedID)
	}
}

func TestAssignPatientToOccupiedBed(t *testing.T) {
	service := NewBedService()
	service.InitGrid(6, 8)

	patient1 := &models.Patient{
		ID:   "P001",
		Name: "Patient 1",
	}

	patient2 := &models.Patient{
		ID:   "P002",
		Name: "Patient 2",
	}

	// Assign first patient
	service.AssignPatient("A01", patient1)

	// Try to assign second patient to same bed
	err := service.AssignPatient("A01", patient2)
	if err == nil {
		t.Error("AssignPatient to occupied bed should fail")
	}
}

func TestRemovePatient(t *testing.T) {
	service := NewBedService()
	service.InitGrid(6, 8)

	patient := &models.Patient{
		ID:   "P001",
		Name: "Test Patient",
	}

	service.AssignPatient("A01", patient)

	// Remove patient
	removed, err := service.RemovePatient("A01")
	if err != nil {
		t.Fatalf("RemovePatient(A01) failed: %v", err)
	}

	if removed.ID != "P001" {
		t.Errorf("Removed patient ID mismatch: got %s, want P001", removed.ID)
	}

	// Verify bed is empty
	bed, _ := service.GetBed("A01")
	if bed.Status != models.BedStatusEmpty {
		t.Errorf("Bed status after removal: got %s, want empty", bed.Status)
	}

	// Verify patient's current bed is cleared
	p, _ := service.GetPatient("P001")
	if p.CurrentBedID != "" {
		t.Errorf("Patient current bed after removal: got %s, want empty", p.CurrentBedID)
	}
}

func TestGetBedsInRadius(t *testing.T) {
	service := NewBedService()
	service.InitGrid(6, 8)

	// Use C04 (row=2, col=3) which is more centered in the grid
	// Manhattan distance 1 from (2,3): (1,3), (2,2), (2,4), (3,3) = B04, C03, C05, D04
	beds, err := service.GetBedsInRadius("C04", 1)
	if err != nil {
		t.Fatalf("GetBedsInRadius(C04, 1) failed: %v", err)
	}

	// Expected: 4 beds (Manhattan distance 1)
	if len(beds) != 4 {
		t.Errorf("Beds in radius 1 mismatch: got %d, want 4", len(beds))
	}

	// Get beds within radius 2 from C04
	// Manhattan distance 2 from (2,3): all cells where |r-2|+|c-3| <= 2 and > 0
	// Distance 1: 4 beds
	// Distance 2: 8 beds (corners + adjacent)
	beds, err = service.GetBedsInRadius("C04", 2)
	if err != nil {
		t.Fatalf("GetBedsInRadius(C04, 2) failed: %v", err)
	}

	// Expected: 12 beds (Manhattan distance 1-2, excluding self)
	if len(beds) != 12 {
		t.Errorf("Beds in radius 2 mismatch: got %d, want 12", len(beds))
	}

	// Test edge case: A01 (corner)
	beds, err = service.GetBedsInRadius("A01", 1)
	if err != nil {
		t.Fatalf("GetBedsInRadius(A01, 1) failed: %v", err)
	}

	// Expected: 2 beds (A02 and B01)
	if len(beds) != 2 {
		t.Errorf("Beds in radius 1 from corner: got %d, want 2", len(beds))
	}
}

func TestUpdateBedStatus(t *testing.T) {
	service := NewBedService()
	service.InitGrid(6, 8)

	// Update to cleaning
	err := service.UpdateBedStatus("A01", models.BedStatusCleaning)
	if err != nil {
		t.Fatalf("UpdateBedStatus(A01, cleaning) failed: %v", err)
	}

	bed, _ := service.GetBed("A01")
	if bed.Status != models.BedStatusCleaning {
		t.Errorf("Bed status mismatch: got %s, want cleaning", bed.Status)
	}

	// Update to blocked
	err = service.UpdateBedStatus("A01", models.BedStatusBlocked)
	if err != nil {
		t.Fatalf("UpdateBedStatus(A01, blocked) failed: %v", err)
	}

	bed, _ = service.GetBed("A01")
	if bed.Status != models.BedStatusBlocked {
		t.Errorf("Bed status mismatch: got %s, want blocked", bed.Status)
	}
}

func TestResetGrid(t *testing.T) {
	service := NewBedService()
	service.InitGrid(6, 8)

	// Add some patients
	patient1 := &models.Patient{ID: "P001", Name: "Patient 1"}
	patient2 := &models.Patient{ID: "P002", Name: "Patient 2"}
	service.AssignPatient("A01", patient1)
	service.AssignPatient("B02", patient2)

	// Reset grid
	err := service.ResetGrid()
	if err != nil {
		t.Fatalf("ResetGrid() failed: %v", err)
	}

	// Verify all beds are empty
	occupied, _ := service.GetOccupiedBeds()
	if len(occupied) != 0 {
		t.Errorf("Occupied beds after reset: got %d, want 0", len(occupied))
	}

	// Verify patients are cleared
	patients := service.GetAllPatients()
	if len(patients) != 0 {
		t.Errorf("Patients after reset: got %d, want 0", len(patients))
	}
}

func TestGetStatistics(t *testing.T) {
	service := NewBedService()
	service.InitGrid(6, 8)

	// Add some patients
	patient1 := &models.Patient{ID: "P001", Name: "Patient 1"}
	patient2 := &models.Patient{ID: "P002", Name: "Patient 2"}
	service.AssignPatient("A01", patient1)
	service.AssignPatient("B02", patient2)

	// Block one bed
	service.UpdateBedStatus("C03", models.BedStatusBlocked)

	stats := service.GetStatistics()

	if stats["totalBeds"].(int) != 48 {
		t.Errorf("Total beds in stats: got %d, want 48", stats["totalBeds"])
	}

	statusCount := stats["statusCount"].(map[models.BedStatus]int)
	if statusCount[models.BedStatusOccupied] != 2 {
		t.Errorf("Occupied beds in stats: got %d, want 2", statusCount[models.BedStatusOccupied])
	}

	if statusCount[models.BedStatusBlocked] != 1 {
		t.Errorf("Blocked beds in stats: got %d, want 1", statusCount[models.BedStatusBlocked])
	}

	if stats["patientCount"].(int) != 2 {
		t.Errorf("Patient count in stats: got %d, want 2", stats["patientCount"])
	}
}

func TestBedIDFormat(t *testing.T) {
	service := NewBedService()
	service.InitGrid(3, 12)

	// Test first bed
	bed, _ := service.GetBed("A01")
	if bed.ID != "A01" {
		t.Errorf("First bed ID: got %s, want A01", bed.ID)
	}

	// Test 10th bed in first row (should be A10)
	bed, _ = service.GetBedByPosition(0, 9)
	if bed.ID != "A10" {
		t.Errorf("10th bed ID: got %s, want A10", bed.ID)
	}

	// Test last bed in first row (should be A12)
	bed, _ = service.GetBedByPosition(0, 11)
	if bed.ID != "A12" {
		t.Errorf("12th bed ID: got %s, want A12", bed.ID)
	}

	// Test first bed in second row
	bed, _ = service.GetBed("B01")
	if bed.ID != "B01" {
		t.Errorf("B01 bed ID: got %s, want B01", bed.ID)
	}
}
