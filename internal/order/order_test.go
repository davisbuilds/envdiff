package order

import (
	"testing"

	"github.com/davisbuilds/envdiff/internal/model"
)

func TestDefinitionsSortByNamePathAndLine(t *testing.T) {
	definitions := []model.EnvVarDefinition{
		{Name: "B", FilePath: "a.env", LineNumber: 1},
		{Name: "A", FilePath: "b.env", LineNumber: 2},
		{Name: "A", FilePath: "a.env", LineNumber: 3},
		{Name: "A", FilePath: "a.env", LineNumber: 1},
	}

	ordered := Definitions(definitions)

	got := []int{ordered[0].LineNumber, ordered[1].LineNumber, ordered[2].LineNumber, ordered[3].LineNumber}
	want := []int{1, 3, 2, 1}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("line order = %v, want %v", got, want)
		}
	}
}

func TestUsagesSortNilLineNumbersBeforeConcreteLines(t *testing.T) {
	line := 4
	usages := []model.EnvVarUsage{
		{Name: "DATABASE_URL", FilePath: "app.py", LineNumber: &line},
		{Name: "DATABASE_URL", FilePath: "app.py"},
	}

	ordered := Usages(usages)

	if ordered[0].LineNumber != nil {
		t.Fatalf("first line number = %v, want nil", *ordered[0].LineNumber)
	}
}

func TestFindingsSortBySeverityCodeVariableAndLocation(t *testing.T) {
	warningVar := "A"
	errorVar := "B"
	findings := []model.Finding{
		{Code: "ENV003", Severity: "info", VariableName: &warningVar},
		{Code: "ENV002", Severity: "warning", VariableName: &warningVar},
		{
			Code:         "ENV001",
			Severity:     "error",
			VariableName: &errorVar,
			Locations:    []model.Location{{FilePath: "b.py", LineNumber: model.IntPtr(1)}},
		},
		{
			Code:         "ENV001",
			Severity:     "error",
			VariableName: &errorVar,
			Locations:    []model.Location{{FilePath: "a.py", LineNumber: model.IntPtr(1)}},
		},
	}

	ordered := Findings(findings)

	if ordered[0].Locations[0].FilePath != "a.py" {
		t.Fatalf("first finding path = %s, want a.py", ordered[0].Locations[0].FilePath)
	}
	if ordered[1].Locations[0].FilePath != "b.py" {
		t.Fatalf("second finding path = %s, want b.py", ordered[1].Locations[0].FilePath)
	}
	if ordered[2].Severity != "warning" {
		t.Fatalf("third severity = %s, want warning", ordered[2].Severity)
	}
	if ordered[3].Severity != "info" {
		t.Fatalf("fourth severity = %s, want info", ordered[3].Severity)
	}
}

func TestResolutionsSortBySourceFileWithoutMutatingInput(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  []string
	}{
		{"empty", nil, []string{}},
		{"single", []string{"app.py"}, []string{"app.py"}},
		{"unordered", []string{"web/app.js", "api/main.py", "api/db.py"}, []string{"api/db.py", "api/main.py", "web/app.js"}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := make([]model.ResolutionDecision, 0, len(test.files))
			for _, file := range test.files {
				input = append(input, model.ResolutionDecision{SourceFile: file})
			}
			before := append([]model.ResolutionDecision(nil), input...)

			ordered := Resolutions(input)

			got := make([]string, 0, len(ordered))
			for _, resolution := range ordered {
				got = append(got, resolution.SourceFile)
			}
			assertStrings(t, got, test.want)
			for index := range before {
				if input[index].SourceFile != before[index].SourceFile {
					t.Fatalf("input mutated at %d: %q, want %q", index, input[index].SourceFile, before[index].SourceFile)
				}
			}
		})
	}
}

func TestBaselineEntriesSortBySuppressionKeyKeepingTiesInInputOrder(t *testing.T) {
	tests := []struct {
		name    string
		entries []model.BaselineEntry
		want    []string
	}{
		{"empty", nil, []string{}},
		{
			"unordered",
			[]model.BaselineEntry{
				{SuppressionKey: "ENV002:B", Code: "ENV002"},
				{SuppressionKey: "ENV001:A", Code: "ENV001"},
			},
			[]string{"ENV001", "ENV002"},
		},
		{
			"ties stable",
			[]model.BaselineEntry{
				{SuppressionKey: "ENV003:C", Code: "third"},
				{SuppressionKey: "ENV001:A", Code: "first"},
				{SuppressionKey: "ENV001:A", Code: "second"},
			},
			[]string{"first", "second", "third"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ordered := BaselineEntries(test.entries)

			got := make([]string, 0, len(ordered))
			for _, entry := range ordered {
				got = append(got, entry.Code)
			}
			assertStrings(t, got, test.want)
		})
	}
}

func assertStrings(t *testing.T, got []string, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}
