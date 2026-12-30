package seed

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotEmpty = errors.New("employees already exist, pass -reset to replace them")

func Store(ctx context.Context, pool *pgxpool.Pool, dataset Dataset, reset bool) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := prepareTables(ctx, tx, reset); err != nil {
			return err
		}
		if err := copyEmployees(ctx, tx, dataset.Employees); err != nil {
			return fmt.Errorf("copy employees: %w", err)
		}
		if err := copySalaryRecords(ctx, tx, dataset.SalaryRecords); err != nil {
			return fmt.Errorf("copy salary records: %w", err)
		}
		_, err := tx.Exec(ctx, `SELECT setval(pg_get_serial_sequence('employees', 'id'), max(id)) FROM employees`)
		return err
	})
}

func prepareTables(ctx context.Context, tx pgx.Tx, reset bool) error {
	if reset {
		_, err := tx.Exec(ctx, `TRUNCATE employees, salary_records RESTART IDENTITY`)
		return err
	}
	var hasEmployees bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM employees)`).Scan(&hasEmployees); err != nil {
		return err
	}
	if hasEmployees {
		return ErrNotEmpty
	}
	return nil
}

func copyEmployees(ctx context.Context, tx pgx.Tx, employees []Employee) error {
	columns := []string{
		"id", "employee_code", "first_name", "last_name", "email", "gender", "job_title",
		"department_id", "job_level_id", "country_code", "hired_on", "terminated_on",
	}
	_, err := tx.CopyFrom(ctx, pgx.Identifier{"employees"}, columns,
		pgx.CopyFromSlice(len(employees), func(index int) ([]any, error) {
			employee := employees[index]
			return []any{
				employee.ID, employee.Code, employee.FirstName, employee.LastName, employee.Email, employee.Gender, employee.JobTitle,
				employee.DepartmentID, employee.JobLevelID, employee.CountryCode, employee.HiredOn, employee.TerminatedOn,
			}, nil
		}))
	return err
}

func copySalaryRecords(ctx context.Context, tx pgx.Tx, records []SalaryRecord) error {
	columns := []string{"employee_id", "annual_amount_minor", "currency_code", "effective_from", "reason"}
	_, err := tx.CopyFrom(ctx, pgx.Identifier{"salary_records"}, columns,
		pgx.CopyFromSlice(len(records), func(index int) ([]any, error) {
			record := records[index]
			return []any{record.EmployeeID, record.AnnualAmountMinor, record.CurrencyCode, record.EffectiveFrom, record.Reason}, nil
		}))
	return err
}
