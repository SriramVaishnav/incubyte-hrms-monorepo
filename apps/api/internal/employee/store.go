package employee

import (
	"context"
	"errors"
	"fmt"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/apperr"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
	checkViolation      = "23514"
)

const selectEmployees = `
	SELECT
		employees.id, employees.employee_code, employees.first_name, employees.last_name, employees.email,
		employees.gender, employees.job_title,
		departments.id AS department_id, departments.name AS department_name,
		job_levels.id AS job_level_id, job_levels.code AS job_level_code, job_levels.name AS job_level_name,
		countries.code AS country_code, countries.name AS country_name,
		employees.hired_on::text AS hired_on, employees.terminated_on::text AS terminated_on,
		(employees.terminated_on IS NULL OR employees.terminated_on > current_date) AS is_active,
		current_salaries.annual_amount_minor, current_salaries.annual_amount_usd::float8 AS annual_amount_usd,
		current_salaries.effective_from::text AS salary_since,
		currencies.code AS currency_code, currencies.minor_unit_digits`

const fromEmployees = `
	FROM employees
	JOIN departments ON departments.id = employees.department_id
	JOIN job_levels ON job_levels.id = employees.job_level_id
	JOIN countries ON countries.code = employees.country_code
	LEFT JOIN current_salaries ON current_salaries.employee_id = employees.id
	JOIN currencies ON currencies.code = COALESCE(current_salaries.currency_code, countries.currency_code)`

const whereFilter = `
	WHERE (@search = '' OR employees.first_name || ' ' || employees.last_name ILIKE @search
		OR employees.email ILIKE @search OR employees.employee_code ILIKE @search OR employees.job_title ILIKE @search)
	AND (@department_id = 0 OR employees.department_id = @department_id)
	AND (@job_level_id = 0 OR employees.job_level_id = @job_level_id)
	AND (@country_code = '' OR employees.country_code = @country_code)
	AND (@status = 'all' OR (employees.terminated_on IS NULL OR employees.terminated_on > current_date) = (@status = 'active'))`

const insertEmployee = `
	WITH next_employee AS (
		SELECT nextval(pg_get_serial_sequence('employees', 'id')) AS id
	), new_employee AS (
		INSERT INTO employees (
			id, employee_code, first_name, last_name, email, gender, job_title,
			department_id, job_level_id, country_code, hired_on
		)
		SELECT id, 'ACME-' || lpad(id::text, greatest(5, length(id::text)), '0'), @first_name, @last_name, @email, @gender, @job_title,
			@department_id, @job_level_id, @country_code, @hired_on::date
		FROM next_employee
		RETURNING id, country_code, hired_on
	)
	INSERT INTO salary_records (employee_id, annual_amount_minor, currency_code, effective_from, reason)
	SELECT new_employee.id, @annual_amount_minor, countries.currency_code, new_employee.hired_on, 'hire'
	FROM new_employee JOIN countries ON countries.code = new_employee.country_code
	RETURNING employee_id`

type Page struct {
	Items    []Employee `json:"items"`
	Total    int        `json:"total"`
	Page     int        `json:"page"`
	PageSize int        `json:"pageSize"`
}

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) List(ctx context.Context, filter Filter) (Page, error) {
	arguments := filter.arguments()
	page := Page{Page: filter.Page, PageSize: filter.PageSize}

	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM employees`+whereFilter, arguments).Scan(&page.Total); err != nil {
		return Page{}, fmt.Errorf("count employees: %w", err)
	}

	arguments["limit"] = filter.PageSize
	arguments["offset"] = (filter.Page - 1) * filter.PageSize
	rows, err := s.pool.Query(ctx,
		selectEmployees+fromEmployees+whereFilter+filter.orderBy()+` LIMIT @limit OFFSET @offset`, arguments)
	if err != nil {
		return Page{}, fmt.Errorf("list employees: %w", err)
	}
	page.Items, err = pgx.CollectRows(rows, pgx.RowToStructByName[Employee])
	return page, err
}

func (s *Store) Get(ctx context.Context, id int64) (Employee, error) {
	rows, err := s.pool.Query(ctx, selectEmployees+fromEmployees+` WHERE employees.id = $1`, id)
	if err != nil {
		return Employee{}, fmt.Errorf("get employee: %w", err)
	}
	found, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Employee])
	if errors.Is(err, pgx.ErrNoRows) {
		return Employee{}, apperr.NotFound("employee not found")
	}
	return found, err
}

func (s *Store) Create(ctx context.Context, newEmployee NewEmployee) (Employee, error) {
	var id int64
	if err := s.pool.QueryRow(ctx, insertEmployee, newEmployee.arguments()).Scan(&id); err != nil {
		return Employee{}, translateWriteError(err)
	}
	return s.Get(ctx, id)
}

func (s *Store) Update(ctx context.Context, id int64, profile Profile) (Employee, error) {
	arguments := profile.arguments()
	arguments["id"] = id
	return s.change(ctx, id, `
		UPDATE employees SET
			first_name = @first_name, last_name = @last_name, email = @email, gender = @gender, job_title = @job_title,
			department_id = @department_id, job_level_id = @job_level_id, country_code = @country_code,
			hired_on = @hired_on::date, updated_at = now()
		WHERE id = @id`, arguments)
}

func (s *Store) Deactivate(ctx context.Context, id int64) (Employee, error) {
	return s.change(ctx, id, `
		UPDATE employees SET terminated_on = greatest(current_date, hired_on), updated_at = now()
		WHERE id = @id`, pgx.NamedArgs{"id": id})
}

func (s *Store) Reactivate(ctx context.Context, id int64) (Employee, error) {
	return s.change(ctx, id, `UPDATE employees SET terminated_on = NULL, updated_at = now() WHERE id = @id`, pgx.NamedArgs{"id": id})
}

func (s *Store) change(ctx context.Context, id int64, statement string, arguments pgx.NamedArgs) (Employee, error) {
	if _, err := s.pool.Exec(ctx, statement, arguments); err != nil {
		return Employee{}, translateWriteError(err)
	}
	return s.Get(ctx, id)
}

func (f Filter) arguments() pgx.NamedArgs {
	return pgx.NamedArgs{
		"search":        f.searchPattern(),
		"department_id": f.DepartmentID,
		"job_level_id":  f.JobLevelID,
		"country_code":  f.CountryCode,
		"status":        f.Status,
	}
}

func (f Filter) orderBy() string {
	direction := "ASC"
	if f.Descending {
		direction = "DESC"
	}
	return " ORDER BY " + fmt.Sprintf(sortColumns[f.Sort], direction) + ", employees.id"
}

func (p Profile) arguments() pgx.NamedArgs {
	return pgx.NamedArgs{
		"first_name":    p.FirstName,
		"last_name":     p.LastName,
		"email":         p.Email,
		"gender":        p.Gender,
		"job_title":     p.JobTitle,
		"department_id": p.DepartmentID,
		"job_level_id":  p.JobLevelID,
		"country_code":  p.CountryCode,
		"hired_on":      p.HiredOn,
	}
}

func (e NewEmployee) arguments() pgx.NamedArgs {
	arguments := e.Profile.arguments()
	arguments["annual_amount_minor"] = e.AnnualAmountMinor
	return arguments
}

func translateWriteError(err error) error {
	var databaseError *pgconn.PgError
	if !errors.As(err, &databaseError) {
		return err
	}
	switch databaseError.Code {
	case uniqueViolation:
		return apperr.Invalid(map[string]string{"email": "is already used by another employee"})
	case foreignKeyViolation:
		return apperr.BadRequest("department, level or country does not exist")
	case checkViolation:
		return apperr.Invalid(map[string]string{"hiredOn": "must be on or before the last working day"})
	default:
		return err
	}
}
