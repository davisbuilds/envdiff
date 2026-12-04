package analyzers

import (
	"bytes"
	"testing"

	"github.com/davisbuilds/envdiff/internal/model"
	"github.com/davisbuilds/envdiff/internal/render"
	"github.com/davisbuilds/envdiff/internal/testutil"
)

func TestCompareAndMatrixJSONKeysAreLexicographic(t *testing.T) {
	t.Chdir(testutil.RepoRoot(t))
	for _, test := range []struct {
		name    string
		command string
		showAll bool
	}{
		{name: "compare-basic", command: "compare"},
		{name: "matrix-basic", command: "matrix"},
		{name: "matrix-show-all", command: "matrix", showAll: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			var (
				data   any
				inputs map[string]any
				err    error
			)
			if test.command == "compare" {
				left := "tests/fixtures/compare/left.env"
				right := "tests/fixtures/compare/right.env"
				data, err = CompareDotenvFiles(left, right)
				inputs = map[string]any{"left": left, "right": right}
			} else {
				data, err = MatrixDotenvFiles(matrixFixturePaths, test.showAll)
				inputs = map[string]any{"paths": matrixFixturePaths, "show_all": test.showAll}
			}
			if err != nil {
				t.Fatalf("analyze dotenv files: %v", err)
			}
			rendered, err := render.JSON(model.NewJsonEnvelope(test.command, inputs, data))
			if err != nil {
				t.Fatalf("render JSON: %v", err)
			}
			sorted, err := render.MarshalIndent(testutil.DecodeJSON(t, []byte(rendered)))
			if err != nil {
				t.Fatalf("render sorted JSON: %v", err)
			}
			if !bytes.Equal([]byte(rendered), sorted) {
				t.Fatalf("JSON keys are not lexicographic\ngot:\n%s\nwant:\n%s", rendered, sorted)
			}
		})
	}
}
