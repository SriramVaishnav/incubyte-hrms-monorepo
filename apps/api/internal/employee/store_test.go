package employee

import (
	"context"
	"errors"
	"testing"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/apperr"
	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/testdb"
)

func createEmployee(t *testing.T, store *Store, change func(*NewEmployee)) Employee {
	t.Helper()
	candidate := validNewEmployee()
	change(&candidate)
	created, err := store.Create(context.Background(), candidate)
	if err != nil {
		t.Fatalf("create employee: %v", err)
	}
	return created
}

func TestStoreLifecycle(t *testing.T) {
	store := NewStore(testdb.New(t))
	ctx := context.Background()

	created := createEmployee(t, store, func(*NewEmployee) {})
	if created.EmployeeCode != "ACME-00001" || !created.IsActive || *created.AnnualAmountMinor != 250000000 || created.CurrencyCode != "INR" {
		t.Errorf("unexpected created employee %+v", created)
	}

	_, err := store.Create(ctx, validNewEmployee())
	var appError *apperr.Error
	if !errors.As(err, &appError) || appError.Fields["email"] == "" {
		t.Errorf("duplicate email error = %v", err)
	}

	profile := validNewEmployee().Profile
	profile.JobTitle = "Senior Engineer"
	updated, err := store.Update(ctx, created.ID, profile)
	if err != nil || updated.JobTitle != "Senior Engineer" {
		t.Errorf("update = %+v, %v", updated, err)
	}

	deactivated, err := store.Deactivate(ctx, created.ID)
	if err != nil || deactivated.IsActive || deactivated.TerminatedOn == nil {
		t.Errorf("deactivate = %+v, %v", deactivated, err)
	}
	reactivated, err := store.Reactivate(ctx, created.ID)
	if err != nil || !reactivated.IsActive {
		t.Errorf("reactivate = %+v, %v", reactivated, err)
	}

	if _, err := store.Get(ctx, 999); !errors.As(err, &appError) || appError.Status != 404 {
		t.Errorf("missing employee error = %v", err)
	}
}

func TestStoreList(t *testing.T) {
	store := NewStore(testdb.New(t))
	ctx := context.Background()

	createEmployee(t, store, func(*NewEmployee) {})
	createEmployee(t, store, func(e *NewEmployee) {
		e.FirstName, e.LastName, e.Email, e.CountryCode, e.DepartmentID = "Liam", "Smith", "liam@acme.example", "US", 4
		e.AnnualAmountMinor = 9000000
	})
	leaver := createEmployee(t, store, func(e *NewEmployee) {
		e.FirstName, e.LastName, e.Email, e.CountryCode = "Yui", "Sato", "yui@acme.example", "JP"
		e.AnnualAmountMinor = 6000000
	})
	if _, err := store.Deactivate(ctx, leaver.ID); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		filter    Filter
		wantNames []string
		wantTotal int
	}{
		{"active by name", Filter{Status: "active", Sort: "name"}, []string{"Asha", "Liam"}, 2},
		{"inactive", Filter{Status: "inactive", Sort: "name"}, []string{"Yui"}, 1},
		{"salary compares across currencies", Filter{Status: "all", Sort: "salary", Descending: true}, []string{"Liam", "Yui", "Asha"}, 3},
		{"full name search", Filter{Status: "all", Sort: "name", Search: "asha rao"}, []string{"Asha"}, 1},
		{"country and department", Filter{Status: "all", Sort: "name", CountryCode: "US", DepartmentID: 4}, []string{"Liam"}, 1},
		{"no match", Filter{Status: "all", Sort: "name", Search: "%"}, []string{}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.filter.Page, tt.filter.PageSize = 1, 10
			page, err := store.List(ctx, tt.filter)
			if err != nil {
				t.Fatal(err)
			}
			if page.Total != tt.wantTotal || len(page.Items) != len(tt.wantNames) {
				t.Fatalf("total = %d with %d items, want %d", page.Total, len(page.Items), tt.wantTotal)
			}
			for index, name := range tt.wantNames {
				if page.Items[index].FirstName != name {
					t.Errorf("item %d = %s, want %s", index, page.Items[index].FirstName, name)
				}
			}
		})
	}

	secondPage, err := store.List(ctx, Filter{Status: "all", Sort: "name", Page: 2, PageSize: 2})
	if err != nil || secondPage.Total != 3 || len(secondPage.Items) != 1 {
		t.Errorf("second page = %+v, %v", secondPage, err)
	}
}
