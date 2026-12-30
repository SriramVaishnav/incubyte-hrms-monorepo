package seed

import (
	"reflect"
	"testing"
	"time"
)

var testOptions = Options{
	EmployeeCount: 2000,
	RandomSeed:    7,
	AsOf:          time.Date(2026, time.December, 1, 0, 0, 0, 0, time.UTC),
}

func TestGenerateIsDeterministic(t *testing.T) {
	if !reflect.DeepEqual(Generate(testOptions), Generate(testOptions)) {
		t.Error("same options produced different datasets")
	}
}

func TestGenerateCreatesUniqueEmployees(t *testing.T) {
	dataset := Generate(testOptions)
	if len(dataset.Employees) != testOptions.EmployeeCount {
		t.Fatalf("employees = %d, want %d", len(dataset.Employees), testOptions.EmployeeCount)
	}

	seenEmails := map[string]bool{}
	for _, employee := range dataset.Employees {
		if seenEmails[employee.Email] {
			t.Fatalf("duplicate email %s", employee.Email)
		}
		seenEmails[employee.Email] = true
	}
}

func TestGenerateSalaryHistoryIsConsistent(t *testing.T) {
	dataset := Generate(testOptions)
	historyByEmployee := map[int64][]SalaryRecord{}
	for _, record := range dataset.SalaryRecords {
		historyByEmployee[record.EmployeeID] = append(historyByEmployee[record.EmployeeID], record)
	}

	for _, employee := range dataset.Employees {
		history := historyByEmployee[employee.ID]
		if len(history) == 0 {
			t.Fatalf("%s has no salary", employee.Code)
		}
		if history[0].Reason != reasonHire || !history[0].EffectiveFrom.Equal(employee.HiredOn) {
			t.Errorf("%s history does not start on the hire date", employee.Code)
		}
		lastDay := testOptions.AsOf
		if employee.TerminatedOn != nil {
			lastDay = *employee.TerminatedOn
		}
		for index, record := range history {
			if record.AnnualAmountMinor <= 0 {
				t.Errorf("%s has salary %d", employee.Code, record.AnnualAmountMinor)
			}
			if record.EffectiveFrom.After(lastDay) {
				t.Errorf("%s has a salary after the last day", employee.Code)
			}
			if index > 0 && !record.EffectiveFrom.After(history[index-1].EffectiveFrom) {
				t.Errorf("%s history is out of order", employee.Code)
			}
		}
	}
}

func TestToMinorUnits(t *testing.T) {
	tests := []struct {
		name    string
		amount  float64
		country countryProfile
		want    int64
	}{
		{"two decimal currency", 84240, countryProfile{minorUnitDigits: 2, roundTo: 500}, 8400000},
		{"zero decimal currency", 5434000, countryProfile{minorUnitDigits: 0, roundTo: 10000}, 5430000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := toMinorUnits(tt.amount, tt.country); got != tt.want {
				t.Errorf("minor units = %d, want %d", got, tt.want)
			}
		})
	}
}
