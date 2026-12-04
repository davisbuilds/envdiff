package analyzers

import (
	"testing"

	"github.com/davisbuilds/envdiff/internal/model"
	"github.com/davisbuilds/envdiff/internal/render"
	"github.com/davisbuilds/envdiff/internal/testutil"
)

func TestCompareDotenvFilesReportsMissingDuplicatesAndKindChanges(t *testing.T) {
	t.Chdir(testutil.RepoRoot(t))
	result, err := CompareDotenvFiles(
		"tests/fixtures/compare/left.env",
		"tests/fixtures/compare/right.env",
	)
	if err != nil {
		t.Fatalf("compare dotenv files: %v", err)
	}

	if result.MissingInLeft[0] != "FEATURE" {
		t.Fatalf("missing_in_left = %#v, want FEATURE", result.MissingInLeft)
	}
	if result.MissingInRight[0] != "DUP_KEY" {
		t.Fatalf("missing_in_right = %#v, want DUP_KEY", result.MissingInRight)
	}
	if result.DuplicatesInLeft[0] != "DUP_KEY" {
		t.Fatalf("duplicates_in_left = %#v, want DUP_KEY", result.DuplicatesInLeft)
	}
	differing := result.DifferingValues
	if differing[0].Name != "DATABASE_URL" {
		t.Fatalf("differing_values = %#v, want DATABASE_URL first", differing)
	}
}

func TestCompareDotenvFilesMatchesGolden(t *testing.T) {
	t.Chdir(testutil.RepoRoot(t))
	result, err := CompareDotenvFiles(
		"tests/fixtures/compare/left.env",
		"tests/fixtures/compare/right.env",
	)
	if err != nil {
		t.Fatalf("compare dotenv files: %v", err)
	}
	envelope := model.NewJsonEnvelope(
		"compare",
		map[string]any{
			"left":  "tests/fixtures/compare/left.env",
			"right": "tests/fixtures/compare/right.env",
		},
		result,
	)
	rendered, err := render.JSON(envelope)
	if err != nil {
		t.Fatalf("render JSON: %v", err)
	}

	got := testutil.DecodeJSON(t, []byte(rendered))
	testutil.AssertGoldenJSON(t, "compare-basic.json", got)
}
