package employee

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func validNewEmployee() NewEmployee {
	return NewEmployee{
		Profile: Profile{
			FirstName: "Asha", LastName: "Rao", Email: "asha@acme.example", Gender: "female", JobTitle: "Engineer",
			DepartmentID: 1, JobLevelID: 2, CountryCode: "IN", HiredOn: "2024-02-01",
		},
		AnnualAmountMinor: 250000000,
	}
}

func TestNewEmployeeProblems(t *testing.T) {
	tests := []struct {
		name      string
		change    func(*NewEmployee)
		wantField string
	}{
		{"valid", func(*NewEmployee) {}, ""},
		{"trims and lowercases email", func(e *NewEmployee) { e.Email = "  Asha@ACME.example " }, ""},
		{"blank name", func(e *NewEmployee) { e.FirstName = "  " }, "firstName"},
		{"bad email", func(e *NewEmployee) { e.Email = "asha" }, "email"},
		{"unknown gender", func(e *NewEmployee) { e.Gender = "x" }, "gender"},
		{"impossible date", func(e *NewEmployee) { e.HiredOn = "2024-02-31" }, "hiredOn"},
		{"zero salary", func(e *NewEmployee) { e.AnnualAmountMinor = 0 }, "annualAmountMinor"},
		{"absurd salary", func(e *NewEmployee) { e.AnnualAmountMinor = maxAnnualAmountMinor + 1 }, "annualAmountMinor"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			candidate := validNewEmployee()
			tt.change(&candidate)
			problems := candidate.Problems()
			if tt.wantField == "" {
				if len(problems) != 0 {
					t.Errorf("unexpected problems %v", problems)
				}
				return
			}
			if len(problems) != 1 || problems[tt.wantField] == "" {
				t.Errorf("problems = %v, want only %s", problems, tt.wantField)
			}
		})
	}
}

func TestParseFilter(t *testing.T) {
	tests := []struct {
		name    string
		query   string
		want    Filter
		wantErr bool
	}{
		{"defaults", "", Filter{Status: "active", Sort: "name", Page: 1, PageSize: 25}, false},
		{"all options", "?search=+rao+&department=3&level=2&country=IN&status=all&sort=salary&order=desc&page=4&pageSize=50",
			Filter{Search: "rao", DepartmentID: 3, JobLevelID: 2, CountryCode: "IN", Status: "all", Sort: "salary", Descending: true, Page: 4, PageSize: 50}, false},
		{"clamps paging", "?page=-2&pageSize=5000", Filter{Status: "active", Sort: "name", Page: 1, PageSize: 100}, false},
		{"rejects unknown sort", "?sort=password", Filter{}, true},
		{"rejects unknown status", "?status=maybe", Filter{}, true},
		{"rejects text page", "?page=two", Filter{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseFilter(httptest.NewRequest(http.MethodGet, "/"+tt.query, nil))
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("filter = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestSearchPatternEscapesWildcards(t *testing.T) {
	if got, want := (Filter{Search: `50%_a`}).searchPattern(), `%50\%\_a%`; got != want {
		t.Errorf("pattern = %s, want %s", got, want)
	}
}
