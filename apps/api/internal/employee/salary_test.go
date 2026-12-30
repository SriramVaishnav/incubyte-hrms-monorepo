package employee

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/apperr"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/testdb"
)

func TestSalaryChangeValidate(t *testing.T) {
	valid := SalaryChange{AnnualAmountMinor: 100, EffectiveFrom: "2025-04-01", Reason: "promotion"}
	tests := []struct {
		name      string
		change    func(*SalaryChange)
		wantField string
	}{
		{"valid", func(*SalaryChange) {}, ""},
		{"negative amount", func(c *SalaryChange) { c.AnnualAmountMinor = -5 }, "annualAmountMinor"},
		{"missing date", func(c *SalaryChange) { c.EffectiveFrom = "" }, "effectiveFrom"},
		{"hire is not a change", func(c *SalaryChange) { c.Reason = "hire" }, "reason"},
		{"long note", func(c *SalaryChange) { c.Note = strings.Repeat("a", maxNoteLength+1) }, "note"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			change := valid
			tt.change(&change)
			err := change.Validate()
			if tt.wantField == "" {
				if err != nil {
					t.Errorf("unexpected error %v", err)
				}
				return
			}
			var appError *apperr.Error
			if !errors.As(err, &appError) || appError.Fields[tt.wantField] == "" {
				t.Errorf("error = %v, want field %s", err, tt.wantField)
			}
		})
	}
}

func TestSalaryHistory(t *testing.T) {
	store := NewStore(testdb.New(t))
	ctx := context.Background()
	person := createEmployee(t, store, func(e *NewEmployee) { e.AnnualAmountMinor = 100000000 })

	nextYear := time.Now().AddDate(1, 0, 0).Format(time.DateOnly)
	changes := []SalaryChange{
		{AnnualAmountMinor: 110000000, EffectiveFrom: "2025-04-01", Reason: "annual_review"},
		{AnnualAmountMinor: 105000000, EffectiveFrom: "2025-04-01", Reason: "correction", Note: "typo"},
		{AnnualAmountMinor: 200000000, EffectiveFrom: nextYear, Reason: "promotion"},
	}
	for _, change := range changes {
		if err := store.ChangeSalary(ctx, person.ID, change); err != nil {
			t.Fatal(err)
		}
	}

	history, err := store.SalaryHistory(ctx, person.ID)
	if err != nil {
		t.Fatal(err)
	}
	wantReasons := []string{"promotion", "correction", "annual_review", "hire"}
	if len(history) != len(wantReasons) {
		t.Fatalf("history has %d records, want %d", len(history), len(wantReasons))
	}
	for index, record := range history {
		if record.Reason != wantReasons[index] {
			t.Errorf("record %d reason = %s, want %s", index, record.Reason, wantReasons[index])
		}
		if wantCurrent := record.Reason == "correction"; record.IsCurrent != wantCurrent {
			t.Errorf("%s current = %v, want %v", record.Reason, record.IsCurrent, wantCurrent)
		}
	}
	if history[3].ChangePercent != nil || *history[2].ChangePercent != 10 {
		t.Errorf("unexpected change percentages")
	}

	updated, err := store.Get(ctx, person.ID)
	if err != nil || *updated.AnnualAmountMinor != 105000000 {
		t.Errorf("current salary = %+v, %v", updated.AnnualAmountMinor, err)
	}
}

func TestChangeSalaryRules(t *testing.T) {
	store := NewStore(testdb.New(t))
	ctx := context.Background()
	person := createEmployee(t, store, func(*NewEmployee) {})
	change := SalaryChange{AnnualAmountMinor: 300000000, EffectiveFrom: "2020-01-01", Reason: "promotion"}

	assertStatus := func(name string, err error, want int) {
		t.Helper()
		var appError *apperr.Error
		if !errors.As(err, &appError) || appError.Status != want {
			t.Errorf("%s error = %v, want status %d", name, err, want)
		}
	}

	assertStatus("before hire", store.ChangeSalary(ctx, person.ID, change), http.StatusUnprocessableEntity)
	assertStatus("missing employee", store.ChangeSalary(ctx, 999, change), http.StatusNotFound)

	if _, err := store.Deactivate(ctx, person.ID); err != nil {
		t.Fatal(err)
	}
	change.EffectiveFrom = "2025-01-01"
	assertStatus("inactive employee", store.ChangeSalary(ctx, person.ID, change), http.StatusConflict)
}
