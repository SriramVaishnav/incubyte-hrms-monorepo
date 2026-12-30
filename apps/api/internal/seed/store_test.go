package seed

import (
	"context"
	"errors"
	"testing"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/testdb"
)

func TestStore(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	options := testOptions
	options.EmployeeCount = 50
	dataset := Generate(options)

	if err := Store(ctx, pool, dataset, false); err != nil {
		t.Fatalf("first store: %v", err)
	}
	if err := Store(ctx, pool, dataset, false); !errors.Is(err, ErrNotEmpty) {
		t.Errorf("second store error = %v, want %v", err, ErrNotEmpty)
	}
	if err := Store(ctx, pool, dataset, true); err != nil {
		t.Fatalf("store with reset: %v", err)
	}

	var employeeCount, salaryCount int
	err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM employees), (SELECT count(*) FROM salary_records)`).
		Scan(&employeeCount, &salaryCount)
	if err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if employeeCount != options.EmployeeCount || salaryCount != len(dataset.SalaryRecords) {
		t.Errorf("stored %d employees and %d salaries, want %d and %d",
			employeeCount, salaryCount, options.EmployeeCount, len(dataset.SalaryRecords))
	}
}
