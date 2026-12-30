package database_test

import (
	"context"
	"testing"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/database"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/testdb"
	"github.com/jackc/pgx/v5/pgxpool"
)

func insertEmployee(t *testing.T, pool *pgxpool.Pool) int64 {
	t.Helper()
	var employeeID int64
	err := pool.QueryRow(context.Background(), `
		INSERT INTO employees (employee_code, first_name, last_name, email, gender, job_title, department_id, job_level_id, country_code, hired_on)
		VALUES ('E1', 'Asha', 'Rao', 'asha@acme.test', 'female', 'Engineer', 1, 1, 'JP', '2020-01-01')
		RETURNING id`).Scan(&employeeID)
	if err != nil {
		t.Fatalf("insert employee: %v", err)
	}
	return employeeID
}

func TestMigrationsAreReversible(t *testing.T) {
	pool := testdb.New(t)

	if err := database.Rollback(pool); err != nil {
		t.Fatalf("rollback: %v", err)
	}
	if err := database.Migrate(pool); err != nil {
		t.Fatalf("migrate again: %v", err)
	}
}

func TestCurrentSalaryIgnoresFutureAndSupersededRecords(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	employeeID := insertEmployee(t, pool)

	_, err := pool.Exec(ctx, `
		INSERT INTO salary_records (employee_id, annual_amount_minor, currency_code, effective_from, reason) VALUES
		($1, 5000000, 'JPY', '2020-01-01', 'hire'),
		($1, 5500000, 'JPY', '2021-01-01', 'annual_review'),
		($1, 6000000, 'JPY', '2021-01-01', 'correction'),
		($1, 9000000, 'JPY', current_date + 30, 'promotion')`, employeeID)
	if err != nil {
		t.Fatalf("insert salaries: %v", err)
	}

	var amountMinor int64
	var amountUSD float64
	err = pool.QueryRow(ctx, `SELECT annual_amount_minor, annual_amount_usd::float8 FROM current_salaries WHERE employee_id = $1`, employeeID).
		Scan(&amountMinor, &amountUSD)
	if err != nil {
		t.Fatalf("read current salary: %v", err)
	}
	if amountMinor != 6000000 {
		t.Errorf("amount = %d, want 6000000", amountMinor)
	}
	if amountUSD != 40200 {
		t.Errorf("usd amount = %v, want 40200", amountUSD)
	}
}

func TestSalaryMustBePositive(t *testing.T) {
	pool := testdb.New(t)
	employeeID := insertEmployee(t, pool)

	_, err := pool.Exec(context.Background(), `
		INSERT INTO salary_records (employee_id, annual_amount_minor, currency_code, effective_from, reason)
		VALUES ($1, 0, 'JPY', '2020-01-01', 'hire')`, employeeID)
	if err == nil {
		t.Error("expected zero salary to be rejected")
	}
}
