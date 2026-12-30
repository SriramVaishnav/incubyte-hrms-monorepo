package employee

import (
	"net/mail"
	"slices"
	"strings"
	"time"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/apperr"
)

const (
	maxTextLength        = 120
	maxAnnualAmountMinor = 1_000_000_000_000
)

var Genders = []string{"female", "male", "non_binary", "undisclosed"}

type Employee struct {
	ID                int64    `json:"id"`
	EmployeeCode      string   `json:"employeeCode"`
	FirstName         string   `json:"firstName"`
	LastName          string   `json:"lastName"`
	Email             string   `json:"email"`
	Gender            string   `json:"gender"`
	JobTitle          string   `json:"jobTitle"`
	DepartmentID      int      `json:"departmentId"`
	DepartmentName    string   `json:"departmentName"`
	JobLevelID        int      `json:"jobLevelId"`
	JobLevelCode      string   `json:"jobLevelCode"`
	JobLevelName      string   `json:"jobLevelName"`
	CountryCode       string   `json:"countryCode"`
	CountryName       string   `json:"countryName"`
	HiredOn           string   `json:"hiredOn"`
	TerminatedOn      *string  `json:"terminatedOn"`
	IsActive          bool     `json:"isActive"`
	AnnualAmountMinor *int64   `json:"annualAmountMinor"`
	AnnualAmountUSD   *float64 `json:"annualAmountUsd" db:"annual_amount_usd"`
	SalarySince       *string  `json:"salarySince"`
	CurrencyCode      string   `json:"currencyCode"`
	MinorUnitDigits   int      `json:"minorUnitDigits"`
}

type Profile struct {
	FirstName    string `json:"firstName"`
	LastName     string `json:"lastName"`
	Email        string `json:"email"`
	Gender       string `json:"gender"`
	JobTitle     string `json:"jobTitle"`
	DepartmentID int    `json:"departmentId"`
	JobLevelID   int    `json:"jobLevelId"`
	CountryCode  string `json:"countryCode"`
	HiredOn      string `json:"hiredOn"`
}

type NewEmployee struct {
	Profile
	AnnualAmountMinor int64 `json:"annualAmountMinor"`
}

func (p *Profile) normalize() {
	for _, field := range []*string{&p.FirstName, &p.LastName, &p.JobTitle, &p.HiredOn, &p.CountryCode} {
		*field = strings.TrimSpace(*field)
	}
	p.Email = strings.ToLower(strings.TrimSpace(p.Email))
}

func (p *Profile) problems() map[string]string {
	p.normalize()
	fields := map[string]string{}
	checkText(fields, "firstName", p.FirstName)
	checkText(fields, "lastName", p.LastName)
	checkText(fields, "jobTitle", p.JobTitle)
	if address, err := mail.ParseAddress(p.Email); err != nil || address.Address != p.Email {
		fields["email"] = "must be a valid email"
	}
	if !slices.Contains(Genders, p.Gender) {
		fields["gender"] = "is not supported"
	}
	if p.DepartmentID < 1 {
		fields["departmentId"] = "is required"
	}
	if p.JobLevelID < 1 {
		fields["jobLevelId"] = "is required"
	}
	if len(p.CountryCode) != 2 {
		fields["countryCode"] = "is required"
	}
	checkDate(fields, "hiredOn", p.HiredOn)
	return fields
}

func (p *Profile) Validate() error {
	return asError(p.problems())
}

func (e *NewEmployee) Problems() map[string]string {
	fields := e.Profile.problems()
	checkAmount(fields, e.AnnualAmountMinor)
	return fields
}

func (e *NewEmployee) Validate() error {
	return asError(e.Problems())
}

func checkText(fields map[string]string, name, value string) {
	switch {
	case value == "":
		fields[name] = "is required"
	case len([]rune(value)) > maxTextLength:
		fields[name] = "is too long"
	}
}

func checkDate(fields map[string]string, name, value string) {
	if _, err := time.Parse(time.DateOnly, value); err != nil {
		fields[name] = "must be a date like 2026-01-31"
	}
}

func checkAmount(fields map[string]string, amountMinor int64) {
	switch {
	case amountMinor <= 0:
		fields["annualAmountMinor"] = "must be more than zero"
	case amountMinor > maxAnnualAmountMinor:
		fields["annualAmountMinor"] = "is too large"
	}
}

func asError(fields map[string]string) error {
	if len(fields) == 0 {
		return nil
	}
	return apperr.Invalid(fields)
}
