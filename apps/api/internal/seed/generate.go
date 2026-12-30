package seed

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"time"
)

const (
	femaleShare         = 0.44
	nonBinaryShare      = 0.01
	undisclosedShare    = 0.02
	attritionShare      = 0.05
	outlierShare        = 0.012
	promotionShare      = 0.18
	missedReviewShare   = 0.12
	femalePayFactor     = 0.97
	salarySpread        = 0.09
	minimumSpreadFactor = 0.75
	maximumSpreadFactor = 1.3
	maximumTenureYears  = 8
	minimumTenureDays   = 14
	reviewMonth         = time.April
	daysPerYear         = 365
)

const (
	reasonHire         = "hire"
	reasonAnnualReview = "annual_review"
	reasonPromotion    = "promotion"
)

type Options struct {
	EmployeeCount int
	RandomSeed    uint64
	AsOf          time.Time
}

type Employee struct {
	ID           int64
	Code         string
	FirstName    string
	LastName     string
	Email        string
	Gender       string
	JobTitle     string
	DepartmentID int16
	JobLevelID   int16
	CountryCode  string
	HiredOn      time.Time
	TerminatedOn *time.Time
}

type SalaryRecord struct {
	EmployeeID        int64
	AnnualAmountMinor int64
	CurrencyCode      string
	EffectiveFrom     time.Time
	Reason            string
}

type Dataset struct {
	Employees     []Employee
	SalaryRecords []SalaryRecord
}

func Generate(options Options) Dataset {
	random := rand.New(rand.NewPCG(options.RandomSeed, 0))
	dataset := Dataset{Employees: make([]Employee, 0, options.EmployeeCount)}

	for id := int64(1); id <= int64(options.EmployeeCount); id++ {
		country := pickWeighted(random, countryProfiles, func(p countryProfile) float64 { return p.headcountShare })
		department := pickWeighted(random, departmentProfiles, func(p departmentProfile) float64 { return p.headcountShare })
		level := pickWeighted(random, levelProfiles, func(p levelProfile) float64 { return p.headcountShare })

		employee := newEmployee(random, id, options.AsOf, country, department, level)
		currentSalary := pickSalary(random, employee.Gender, country, department, level)

		dataset.Employees = append(dataset.Employees, employee)
		dataset.SalaryRecords = append(dataset.SalaryRecords,
			newSalaryHistory(random, employee, currentSalary, options.AsOf, country)...)
	}
	return dataset
}

func newEmployee(random *rand.Rand, id int64, asOf time.Time, country countryProfile, department departmentProfile, level levelProfile) Employee {
	gender := pickGender(random)
	firstNames := country.femaleNames
	if gender == "male" || (gender != "female" && random.Float64() < 0.5) {
		firstNames = country.maleNames
	}
	firstName := pick(random, firstNames)
	lastName := pick(random, country.lastNames)

	tenureDays := minimumTenureDays + random.IntN(maximumTenureYears*daysPerYear)
	hiredOn := asOf.AddDate(0, 0, -tenureDays)

	var terminatedOn *time.Time
	if random.Float64() < attritionShare {
		lastDay := hiredOn.AddDate(0, 0, 1+random.IntN(tenureDays))
		terminatedOn = &lastDay
	}

	return Employee{
		ID:           id,
		Code:         fmt.Sprintf("ACME-%05d", id),
		FirstName:    firstName,
		LastName:     lastName,
		Email:        newEmail(firstName, lastName, id),
		Gender:       gender,
		JobTitle:     newJobTitle(department, level),
		DepartmentID: department.id,
		JobLevelID:   level.id,
		CountryCode:  country.code,
		HiredOn:      hiredOn,
		TerminatedOn: terminatedOn,
	}
}

func newJobTitle(department departmentProfile, level levelProfile) string {
	if level.leadsFunction {
		return level.titlePrefix + department.functionName
	}
	return level.titlePrefix + department.jobTitle
}

func newEmail(firstName, lastName string, id int64) string {
	localPart := strings.ReplaceAll(strings.ToLower(firstName+"."+lastName), " ", "")
	return fmt.Sprintf("%s%d@acme.example", localPart, id)
}

func pickGender(random *rand.Rand) string {
	draw := random.Float64()
	switch {
	case draw < femaleShare:
		return "female"
	case draw < femaleShare+nonBinaryShare:
		return "non_binary"
	case draw < femaleShare+nonBinaryShare+undisclosedShare:
		return "undisclosed"
	default:
		return "male"
	}
}

func pickSalary(random *rand.Rand, gender string, country countryProfile, department departmentProfile, level levelProfile) float64 {
	spread := clamp(1+random.NormFloat64()*salarySpread, minimumSpreadFactor, maximumSpreadFactor)
	salaryUSD := level.baseSalaryUSD * country.salaryMultiplier * department.salaryMultiplier * spread
	if gender == "female" {
		salaryUSD *= femalePayFactor
	}
	if random.Float64() < outlierShare {
		salaryUSD *= pick(random, []float64{0.55, 0.6, 1.6, 1.75})
	}
	return salaryUSD * country.unitsPerUSD
}

func newSalaryHistory(random *rand.Rand, employee Employee, currentSalary float64, asOf time.Time, country countryProfile) []SalaryRecord {
	lastDay := asOf
	if employee.TerminatedOn != nil {
		lastDay = *employee.TerminatedOn
	}

	effectiveDates := []time.Time{employee.HiredOn}
	for year := employee.HiredOn.Year() + 1; year <= lastDay.Year(); year++ {
		reviewDate := time.Date(year, reviewMonth, 1, 0, 0, 0, 0, time.UTC)
		if reviewDate.After(lastDay) || random.Float64() < missedReviewShare {
			continue
		}
		effectiveDates = append(effectiveDates, reviewDate)
	}

	records := make([]SalaryRecord, len(effectiveDates))
	amount := currentSalary
	for index := len(effectiveDates) - 1; index >= 0; index-- {
		reason, raise := reasonHire, 0.0
		if index > 0 {
			reason, raise = pickRaise(random)
		}
		records[index] = SalaryRecord{
			EmployeeID:        employee.ID,
			AnnualAmountMinor: toMinorUnits(amount, country),
			CurrencyCode:      country.currencyCode,
			EffectiveFrom:     effectiveDates[index],
			Reason:            reason,
		}
		amount /= 1 + raise
	}
	return records
}

func pickRaise(random *rand.Rand) (string, float64) {
	if random.Float64() < promotionShare {
		return reasonPromotion, 0.10 + random.Float64()*0.10
	}
	return reasonAnnualReview, 0.02 + random.Float64()*0.05
}

func toMinorUnits(amount float64, country countryProfile) int64 {
	rounded := math.Round(amount/country.roundTo) * country.roundTo
	return int64(rounded) * int64(math.Pow10(country.minorUnitDigits))
}

func clamp(value, lowest, highest float64) float64 {
	return math.Min(math.Max(value, lowest), highest)
}

func pick[T any](random *rand.Rand, items []T) T {
	return items[random.IntN(len(items))]
}

func pickWeighted[T any](random *rand.Rand, items []T, weightOf func(T) float64) T {
	total := 0.0
	for _, item := range items {
		total += weightOf(item)
	}
	remaining := random.Float64() * total
	for _, item := range items {
		remaining -= weightOf(item)
		if remaining < 0 {
			return item
		}
	}
	return items[len(items)-1]
}
