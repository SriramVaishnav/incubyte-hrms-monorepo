package employee

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/apperr"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/reference"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/respond"
	"github.com/jackc/pgx/v5"
)

const (
	maxImportBytes = 2 << 20
	maxImportRows  = 5000
	byteOrderMark  = "\uFEFF"
)

var importColumns = []string{
	"first_name", "last_name", "email", "gender", "job_title", "department", "job_level", "country", "hired_on", "annual_salary",
}

var exportColumns = append([]string{"employee_code"}, append(slices.Clone(importColumns), "currency", "annual_salary_usd", "last_working_day")...)

type RowProblem struct {
	Line    int    `json:"line"`
	Column  string `json:"column"`
	Message string `json:"message"`
}

type ImportResult struct {
	TotalRows int          `json:"totalRows"`
	ValidRows int          `json:"validRows"`
	Imported  int          `json:"imported"`
	Problems  []RowProblem `json:"problems"`
}

type importRow struct {
	line     int
	employee NewEmployee
}

type lookups struct {
	countries   map[string]reference.Country
	departments map[string]int
	jobLevels   map[string]int
}

var columnByField = map[string]string{
	"firstName": "first_name", "lastName": "last_name", "email": "email", "gender": "gender", "jobTitle": "job_title",
	"departmentId": "department", "jobLevelId": "job_level", "countryCode": "country", "hiredOn": "hired_on",
	"annualAmountMinor": "annual_salary",
}

func newLookups(data reference.Data) lookups {
	found := lookups{countries: map[string]reference.Country{}, departments: map[string]int{}, jobLevels: map[string]int{}}
	for _, country := range data.Countries {
		found.countries[strings.ToLower(country.Code)] = country
		found.countries[strings.ToLower(country.Name)] = country
	}
	for _, department := range data.Departments {
		found.departments[strings.ToLower(department.Name)] = department.ID
	}
	for _, level := range data.JobLevels {
		found.jobLevels[strings.ToLower(level.Code)] = level.ID
		found.jobLevels[strings.ToLower(level.Name)] = level.ID
	}
	return found
}

func parseImport(source io.Reader, known lookups) ([]importRow, ImportResult, error) {
	content, err := io.ReadAll(source)
	if err != nil {
		return nil, ImportResult{}, apperr.New(http.StatusRequestEntityTooLarge, "file is larger than 2 MB")
	}
	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(content, []byte(byteOrderMark))))
	reader.TrimLeadingSpace = true

	header, err := reader.Read()
	if err != nil {
		return nil, ImportResult{}, apperr.BadRequest("file is empty or not a CSV")
	}
	positions := map[string]int{}
	for index, column := range header {
		positions[strings.ToLower(strings.TrimSpace(column))] = index
	}
	for _, column := range importColumns {
		if _, present := positions[column]; !present {
			return nil, ImportResult{}, apperr.BadRequest("column " + column + " is missing")
		}
	}

	result := ImportResult{Problems: []RowProblem{}}
	var validRows []importRow
	lineByEmail := map[string]int{}
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, ImportResult{}, apperr.BadRequest("file is not a valid CSV: " + err.Error())
		}
		result.TotalRows++
		if result.TotalRows > maxImportRows {
			return nil, ImportResult{}, apperr.BadRequest(fmt.Sprintf("file has more than %d rows", maxImportRows))
		}

		line, _ := reader.FieldPos(0)
		candidate, problems := known.toEmployee(func(column string) string { return strings.TrimSpace(record[positions[column]]) })
		if firstLine, repeated := lineByEmail[candidate.Email]; repeated && problems["email"] == "" {
			problems["email"] = fmt.Sprintf("is already used on line %d", firstLine)
		}
		lineByEmail[candidate.Email] = line

		if len(problems) == 0 {
			validRows = append(validRows, importRow{line: line, employee: candidate})
			continue
		}
		for _, column := range importColumns {
			for field, message := range problems {
				if columnByField[field] == column {
					result.Problems = append(result.Problems, RowProblem{Line: line, Column: column, Message: message})
				}
			}
		}
	}
	if result.TotalRows == 0 {
		return nil, ImportResult{}, apperr.BadRequest("file has no employees")
	}
	return validRows, result, nil
}

func (l lookups) toEmployee(cell func(column string) string) (NewEmployee, map[string]string) {
	country, countryFound := l.countries[strings.ToLower(cell("country"))]
	candidate := NewEmployee{Profile: Profile{
		FirstName:    cell("first_name"),
		LastName:     cell("last_name"),
		Email:        cell("email"),
		Gender:       strings.ReplaceAll(strings.ToLower(cell("gender")), "-", "_"),
		JobTitle:     cell("job_title"),
		DepartmentID: l.departments[strings.ToLower(cell("department"))],
		JobLevelID:   l.jobLevels[strings.ToLower(cell("job_level"))],
		CountryCode:  country.Code,
		HiredOn:      cell("hired_on"),
	}}

	amountMinor, amountError := parseAmount(cell("annual_salary"), country.MinorUnitDigits)
	candidate.AnnualAmountMinor = amountMinor
	problems := candidate.Problems()

	if amountError != nil && countryFound {
		problems["annualAmountMinor"] = amountError.Error()
	}
	if !countryFound {
		problems["countryCode"] = "is not a known country"
		delete(problems, "annualAmountMinor")
	}
	if candidate.DepartmentID == 0 {
		problems["departmentId"] = "is not a known department"
	}
	if candidate.JobLevelID == 0 {
		problems["jobLevelId"] = "is not a known level"
	}
	return candidate, problems
}

func parseAmount(raw string, minorUnitDigits int) (int64, error) {
	whole, fraction, _ := strings.Cut(strings.ReplaceAll(raw, ",", ""), ".")
	if whole == "" {
		return 0, errors.New("must be a number")
	}
	if len(strings.TrimRight(fraction, "0")) > minorUnitDigits {
		return 0, fmt.Errorf("allows at most %d decimal places", minorUnitDigits)
	}
	padded := (fraction + strings.Repeat("0", minorUnitDigits))[:minorUnitDigits]
	amount, err := strconv.ParseInt(whole+padded, 10, 64)
	if err != nil {
		return 0, errors.New("must be a number")
	}
	return amount, nil
}

func (s *Store) takenEmails(ctx context.Context, rows []importRow) (map[string]bool, error) {
	emails := make([]string, len(rows))
	for index, row := range rows {
		emails[index] = row.employee.Email
	}
	found, err := s.pool.Query(ctx, `SELECT lower(email) FROM employees WHERE lower(email) = ANY($1)`, emails)
	if err != nil {
		return nil, err
	}
	taken := map[string]bool{}
	var email string
	_, err = pgx.ForEachRow(found, []any{&email}, func() error {
		taken[email] = true
		return nil
	})
	return taken, err
}

func (s *Store) createMany(ctx context.Context, rows []importRow) error {
	batch := &pgx.Batch{}
	for _, row := range rows {
		batch.Queue(insertEmployee, row.employee.arguments())
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		return translateWriteError(tx.SendBatch(ctx, batch).Close())
	})
}

func (s *Store) Import(ctx context.Context, source io.Reader, dryRun bool) (ImportResult, error) {
	data, err := reference.Load(ctx, s.pool)
	if err != nil {
		return ImportResult{}, err
	}
	rows, result, err := parseImport(source, newLookups(data))
	if err != nil {
		return ImportResult{}, err
	}
	taken, err := s.takenEmails(ctx, rows)
	if err != nil {
		return ImportResult{}, err
	}
	for _, row := range rows {
		if taken[row.employee.Email] {
			result.Problems = append(result.Problems, RowProblem{Line: row.line, Column: "email", Message: "is already used by another employee"})
			continue
		}
		result.ValidRows++
	}
	slices.SortStableFunc(result.Problems, func(a, b RowProblem) int { return a.Line - b.Line })

	if dryRun || len(result.Problems) > 0 {
		return result, nil
	}
	if err := s.createMany(ctx, rows); err != nil {
		return ImportResult{}, err
	}
	result.Imported = len(rows)
	return result, nil
}

func (s *Store) Export(ctx context.Context, filter Filter) ([]Employee, error) {
	rows, err := s.pool.Query(ctx, selectEmployees+fromEmployees+whereFilter+filter.orderBy(), filter.arguments())
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[Employee])
}

func (e Employee) exportRecord() []string {
	salary, salaryUSD, lastWorkingDay := "", "", ""
	if e.AnnualAmountMinor != nil && e.AnnualAmountUSD != nil {
		majorUnits := float64(*e.AnnualAmountMinor) / math.Pow10(e.MinorUnitDigits)
		salary = strconv.FormatFloat(majorUnits, 'f', e.MinorUnitDigits, 64)
		salaryUSD = strconv.FormatFloat(*e.AnnualAmountUSD, 'f', 2, 64)
	}
	if e.TerminatedOn != nil {
		lastWorkingDay = *e.TerminatedOn
	}
	record := []string{
		e.EmployeeCode, e.FirstName, e.LastName, e.Email, e.Gender, e.JobTitle, e.DepartmentName, e.JobLevelCode,
		e.CountryCode, e.HiredOn, salary, e.CurrencyCode, salaryUSD, lastWorkingDay,
	}
	for index, value := range record {
		record[index] = escapeFormula(value)
	}
	return record
}

func escapeFormula(value string) string {
	if value != "" && strings.ContainsRune("=+-@\t\r", rune(value[0])) {
		return "'" + value
	}
	return value
}

func (h *Handler) importCSV(w http.ResponseWriter, r *http.Request) error {
	dryRun := r.URL.Query().Get("dryRun") == "true"
	result, err := h.store.Import(r.Context(), http.MaxBytesReader(w, r.Body, maxImportBytes), dryRun)
	if err != nil {
		return err
	}
	respond.JSON(w, http.StatusOK, result)
	return nil
}

func (h *Handler) exportCSV(w http.ResponseWriter, r *http.Request) error {
	filter, err := ParseFilter(r)
	if err != nil {
		return err
	}
	employees, err := h.store.Export(r.Context(), filter)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="employees.csv"`)
	writer := csv.NewWriter(w)
	records := make([][]string, 0, len(employees)+1)
	records = append(records, exportColumns)
	for _, person := range employees {
		records = append(records, person.exportRecord())
	}
	return writer.WriteAll(records)
}
