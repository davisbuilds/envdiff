package analyzers

import (
	"github.com/davisbuilds/envdiff/internal/dotenv"
	"github.com/davisbuilds/envdiff/internal/model"
	"github.com/davisbuilds/envdiff/internal/order"
)

func MatrixDotenvFiles(paths []string, showAll bool) (model.MatrixResult, error) {
	type parsedFile struct {
		path   string
		result model.DotenvParseResult
	}

	parsed := []parsedFile{}
	latestByPath := map[string]map[string]model.EnvVarDefinition{}
	definitionsByPath := map[string][]model.EnvVarDefinition{}
	allNameSet := map[string]struct{}{}
	for _, path := range paths {
		result, err := dotenv.Parse(path)
		if err != nil {
			return model.MatrixResult{}, err
		}
		parsed = append(parsed, parsedFile{path: path, result: result})
		latest := latestByName(result.Definitions)
		latestByPath[path] = latest
		definitionsByPath[path] = result.Definitions
		for name := range latest {
			allNameSet[name] = struct{}{}
		}
	}

	allNames := make([]string, 0, len(allNameSet))
	for name := range allNameSet {
		allNames = append(allNames, name)
	}
	allNames = order.Strings(allNames)

	variables := []model.MatrixVariable{}
	inconsistentCount := 0
	for _, name := range allNames {
		files := []model.MatrixFile{}
		kindSet := map[string]struct{}{}
		presentIn := []string{}
		missingIn := []string{}
		duplicatesIn := []string{}

		for _, path := range paths {
			definition, ok := latestByPath[path][name]
			if !ok {
				files = append(files, model.MatrixFile{Path: path, Presence: "missing"})
				missingIn = append(missingIn, path)
				continue
			}

			kindSet[definition.NormalizedValueKind] = struct{}{}
			presentIn = append(presentIn, path)
			isDuplicate := hasDuplicateDefinition(definitionsByPath[path], name)
			if isDuplicate {
				duplicatesIn = append(duplicatesIn, path)
			}
			files = append(files, model.MatrixFile{
				IsDuplicate: &isDuplicate,
				Path:        path,
				Presence:    "present",
				ValueKind:   model.StringPtr(definition.NormalizedValueKind),
			})
		}

		valueKinds := make([]string, 0, len(kindSet))
		for kind := range kindSet {
			valueKinds = append(valueKinds, kind)
		}
		valueKinds = order.Strings(valueKinds)
		inconsistent := len(missingIn) > 0 || len(valueKinds) > 1 || len(duplicatesIn) > 0
		if inconsistent {
			inconsistentCount++
		}

		variable := model.MatrixVariable{
			DuplicatesIn: duplicatesIn,
			Files:        files,
			MissingIn:    missingIn,
			Name:         name,
			PresentIn:    presentIn,
			Status:       "consistent",
			ValueKinds:   valueKinds,
		}
		if inconsistent {
			variable.Status = "inconsistent"
		}
		if showAll || inconsistent {
			variables = append(variables, variable)
		}
	}

	warnings := []string{}
	for _, item := range parsed {
		warnings = append(warnings, item.result.Warnings...)
	}

	return model.MatrixResult{
		FileCount:                 len(paths),
		InconsistentVariableCount: inconsistentCount,
		Paths:                     append([]string(nil), paths...),
		ShowAll:                   showAll,
		VariableCount:             len(allNames),
		Variables:                 variables,
		Warnings:                  order.Strings(warnings),
	}, nil
}

func hasDuplicateDefinition(definitions []model.EnvVarDefinition, name string) bool {
	for _, definition := range definitions {
		if definition.Name == name && definition.IsDuplicate {
			return true
		}
	}
	return false
}
