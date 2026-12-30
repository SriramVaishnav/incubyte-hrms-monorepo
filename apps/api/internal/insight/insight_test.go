package insight

import (
	"context"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/employee"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/testdb"
)

func seedPeople(t *testing.T, store *employee.Store) {
	t.Helper()
	people := []struct {
		gender       string
		departmentID int
		salaryUSD    int64
	}{
		{"female", 1, 90000}, {"female", 1, 90000}, {"female", 1, 90000},
		{"male", 1, 100000}, {"male", 1, 100000}, {"male", 1, 100000},
		{"male", 1, 200000}, {"female", 1, 50000},
		{"male", 4, 60000},
	}
	for index, person := range people {
		_, err := store.Create(context.Background(), employee.NewEmployee{
			Profile: employee.Profile{
				FirstName: "Person", LastName: fmt.Sprint(index), Email: fmt.Sprintf("person%d@acme.example", index),
				Gender: person.gender, JobTitle: "Engineer", DepartmentID: person.departmentID, JobLevelID: 2,
				CountryCode: "US", HiredOn: "2024-01-01",
			},
			AnnualAmountMinor: person.salaryUSD * 100,
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func assertClose(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 0.01 {
		t.Errorf("%s = %v, want %v", name, got, want)
	}
}

func TestInsights(t *testing.T) {
	pool := testdb.New(t)
	employees := employee.NewStore(pool)
	seedPeople(t, employees)
	store := NewStore(pool)
	ctx := context.Background()
	engineering := Scope{DepartmentID: 1}

	t.Run("overview covers active people in scope", func(t *testing.T) {
		overview, err := store.Overview(ctx, engineering)
		if err != nil {
			t.Fatal(err)
		}
		if overview.Headcount != 8 {
			t.Errorf("headcount = %d, want 8", overview.Headcount)
		}
		assertClose(t, "payroll", overview.PayrollUSD, 820000)
		assertClose(t, "median", overview.MedianUSD, 95000)
	})

	t.Run("overview handles an empty scope", func(t *testing.T) {
		overview, err := store.Overview(ctx, Scope{CountryCode: "BR"})
		if err != nil || overview.Headcount != 0 || overview.MedianUSD != 0 {
			t.Errorf("overview = %+v, %v", overview, err)
		}
	})

	t.Run("breakdown groups by department", func(t *testing.T) {
		groups, err := store.Breakdown(ctx, "department", Scope{})
		if err != nil {
			t.Fatal(err)
		}
		if len(groups) != 2 || groups[0].Label != "Engineering" || groups[1].Headcount != 1 {
			t.Errorf("groups = %+v", groups)
		}
		if _, err := store.Breakdown(ctx, "gender; DROP TABLE employees", Scope{}); err == nil {
			t.Error("expected unknown dimension to be rejected")
		}
	})

	t.Run("gender gap compares medians and peers", func(t *testing.T) {
		gap, err := store.GenderGap(ctx, engineering)
		if err != nil {
			t.Fatal(err)
		}
		assertClose(t, "raw gap", *gap.RawGapPercent, 10)
		assertClose(t, "adjusted gap", *gap.AdjustedGapPercent, 36)
		if gap.ComparedPeople != 8 {
			t.Errorf("compared people = %d, want 8", gap.ComparedPeople)
		}
	})

	t.Run("gender gap is unknown without both genders", func(t *testing.T) {
		gap, err := store.GenderGap(ctx, Scope{DepartmentID: 4})
		if err != nil || gap.RawGapPercent != nil || gap.AdjustedGapPercent != nil {
			t.Errorf("gap = %+v, %v", gap, err)
		}
	})

	t.Run("outliers need enough peers", func(t *testing.T) {
		outliers, err := store.Outliers(ctx, Scope{})
		if err != nil {
			t.Fatal(err)
		}
		if len(outliers) != 2 || outliers[0].AmountUSD != 200000 || outliers[1].AmountUSD != 50000 {
			t.Errorf("outliers = %+v", outliers)
		}
	})

	t.Run("corrections do not count as raises", func(t *testing.T) {
		recentDate := time.Now().AddDate(0, -1, 0).Format(time.DateOnly)
		for _, change := range []employee.SalaryChange{
			{AnnualAmountMinor: 9900000, EffectiveFrom: recentDate, Reason: "annual_review"},
			{AnnualAmountMinor: 9950000, EffectiveFrom: recentDate, Reason: "correction"},
		} {
			if err := employees.ChangeSalary(ctx, 1, change); err != nil {
				t.Fatal(err)
			}
		}
		overview, err := store.Overview(ctx, engineering)
		if err != nil || overview.RecentRaises != 1 {
			t.Fatalf("overview = %+v, %v", overview, err)
		}
		assertClose(t, "median raise", overview.MedianRaiseRate, 10)
	})
}
