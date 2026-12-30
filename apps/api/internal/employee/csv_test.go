package employee

import (
	"context"
	"strings"
	"testing"

	"github.com/SriramVaishnav/incubyte-hrms-monorepo/apps/api/internal/testdb"
)

const importHeader = "first_name,last_name,email,gender,job_title,department,job_level,country,hired_on,annual_salary\n"

func TestParseAmount(t *testing.T) {
	tests := []struct {
		raw     string
		digits  int
		want    int64
		wantErr bool
	}{
		{"85000", 2, 8500000, false},
		{"85,000.5", 2, 8500050, false},
		{"85000.10", 2, 8500010, false},
		{"5400000", 0, 5400000, false},
		{"5400000.00", 0, 5400000, false},
		{"5400000.5", 0, 0, true},
		{"1.234", 2, 0, true},
		{"lots", 2, 0, true},
		{"", 2, 0, true},
	}
	for _, tt := range tests {
		got, err := parseAmount(tt.raw, tt.digits)
		if got != tt.want || (err != nil) != tt.wantErr {
			t.Errorf("parseAmount(%q, %d) = %d, %v", tt.raw, tt.digits, got, err)
		}
	}
}

func TestEscapeFormula(t *testing.T) {
	for value, want := range map[string]string{"=1+1": "'=1+1", "@cmd": "'@cmd", "Asha": "Asha", "": ""} {
		if got := escapeFormula(value); got != want {
			t.Errorf("escapeFormula(%q) = %q, want %q", value, got, want)
		}
	}
}

func TestImport(t *testing.T) {
	store := NewStore(testdb.New(t))
	ctx := context.Background()
	createEmployee(t, store, func(*NewEmployee) {})

	mixed := importHeader +
		"Mia,Weber,mia@acme.example,female,Designer,design,L2,Germany,2025-01-06,68000\n" +
		"Ren,Ito,mia@acme.example,male,Analyst,Finance,Senior,JP,2025-01-06,7000000\n" +
		"Tom,Hall,tom@acme.example,male,Analyst,Astrology,L2,GB,2025-01-06,abc\n" +
		"Asha,Rao,ASHA@acme.example,female,Analyst,Finance,L2,IN,2025-01-06,900000\n"
	result, err := store.Import(ctx, strings.NewReader(mixed), false)
	if err != nil {
		t.Fatal(err)
	}
	wantProblems := []RowProblem{
		{3, "email", "is already used on line 2"},
		{4, "department", "is not a known department"},
		{4, "annual_salary", "must be a number"},
		{5, "email", "is already used by another employee"},
	}
	if result.TotalRows != 4 || result.ValidRows != 1 || result.Imported != 0 || len(result.Problems) != len(wantProblems) {
		t.Fatalf("result = %+v", result)
	}
	for index, want := range wantProblems {
		if result.Problems[index] != want {
			t.Errorf("problem %d = %+v, want %+v", index, result.Problems[index], want)
		}
	}

	valid := byteOrderMark + importHeader +
		"Mia,Weber,mia@acme.example,female,Designer,design,L2,Germany,2025-01-06,68000\n" +
		"Ren,Ito,ren@acme.example,male,Analyst,Finance,Senior,JP,2025-01-06,7000000\n"
	preview, err := store.Import(ctx, strings.NewReader(valid), true)
	if err != nil || preview.ValidRows != 2 || preview.Imported != 0 {
		t.Fatalf("preview = %+v, %v", preview, err)
	}
	imported, err := store.Import(ctx, strings.NewReader(valid), false)
	if err != nil || imported.Imported != 2 {
		t.Fatalf("import = %+v, %v", imported, err)
	}

	exported, err := store.Export(ctx, Filter{Status: "all", Sort: "name", Search: "ren@"})
	if err != nil || len(exported) != 1 || exported[0].exportRecord()[10] != "7000000" {
		t.Errorf("export = %+v, %v", exported, err)
	}
}

func TestImportRejectsBadFiles(t *testing.T) {
	for name, content := range map[string]string{
		"empty":          "",
		"missing column": "first_name,last_name\nA,B\n",
		"no rows":        importHeader,
		"ragged row":     importHeader + "a,b\n",
	} {
		if _, _, err := parseImport(strings.NewReader(content), lookups{}); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
