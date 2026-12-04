package render

import (
	"fmt"
	"strings"

	"github.com/davisbuilds/envdiff/internal/model"
)

func CompareResult(result model.CompareResult) string {
	lines := []string{
		fmt.Sprintf("Compare %s vs %s", result.LeftPath, result.RightPath),
		fmt.Sprintf("Missing in left: %s", joinStrings(result.MissingInLeft)),
		fmt.Sprintf("Missing in right: %s", joinStrings(result.MissingInRight)),
		fmt.Sprintf("Duplicates in left: %s", joinStrings(result.DuplicatesInLeft)),
		fmt.Sprintf("Duplicates in right: %s", joinStrings(result.DuplicatesInRight)),
	}

	differing := result.DifferingValues
	if len(differing) > 0 {
		lines = append(lines, "Differing values:")
		for _, item := range differing {
			lines = append(
				lines,
				fmt.Sprintf(
					"  %s: %s=%s vs %s=%s",
					item.Name,
					item.LeftKind,
					item.LeftValue,
					item.RightKind,
					item.RightValue,
				),
			)
		}
	}

	return strings.Join(lines, "\n")
}

func MatrixResult(result model.MatrixResult) string {
	lines := []string{
		fmt.Sprintf("Matrix files: %d", result.FileCount),
		fmt.Sprintf("Variables: %d", result.VariableCount),
		fmt.Sprintf("Inconsistent: %d", result.InconsistentVariableCount),
	}

	warnings := result.Warnings
	if len(warnings) > 0 {
		lines = append(lines, fmt.Sprintf("Warnings: %d", len(warnings)))
	}

	variables := result.Variables
	if len(variables) == 0 {
		lines = append(lines, "No variables matched the selected view.")
		return strings.Join(lines, "\n")
	}

	lines = append(lines, "Variables:")
	for _, variable := range variables {
		reasons := []string{}
		if len(variable.MissingIn) > 0 {
			reasons = append(reasons, "missing")
		}
		if len(variable.ValueKinds) > 1 {
			reasons = append(reasons, "kind-mismatch")
		}
		if len(variable.DuplicatesIn) > 0 {
			reasons = append(reasons, "duplicate")
		}
		reasonText := strings.Join(reasons, ", ")
		if reasonText == "" {
			reasonText = "consistent"
		}
		lines = append(lines, fmt.Sprintf("  %s [%s]", variable.Name, reasonText))
		for _, fileEntry := range variable.Files {
			if fileEntry.Presence == "missing" {
				lines = append(lines, fmt.Sprintf("    %s: missing", fileEntry.Path))
				continue
			}
			suffix := ""
			if fileEntry.ValueKind != nil {
				suffix = *fileEntry.ValueKind
			}
			if fileEntry.IsDuplicate != nil && *fileEntry.IsDuplicate {
				suffix += ", duplicate"
			}
			lines = append(lines, fmt.Sprintf("    %s: present (%s)", fileEntry.Path, suffix))
		}
	}

	return strings.Join(lines, "\n")
}

func ScanResult(scanResult model.RepoScanResult) string {
	lines := []string{
		fmt.Sprintf("Scan root: %s", scanResult.RootPath),
		fmt.Sprintf("Definitions: %d", len(scanResult.Definitions)),
		fmt.Sprintf("Usages: %d", len(scanResult.Usages)),
		fmt.Sprintf("Contracts: %d", len(scanResult.Contracts)),
	}

	if len(scanResult.Contracts) > 0 {
		lines = append(lines, "Contracts:")
		for _, contract := range scanResult.Contracts {
			statuses := strings.Join(contract.Status, ",")
			if statuses == "" {
				statuses = "none"
			}
			lines = append(
				lines,
				fmt.Sprintf("  %s [%s] (%s)", contract.Name, contract.Requiredness, statuses),
			)
		}
	}

	return strings.Join(lines, "\n")
}

func GenerateResult(
	variableCount int,
	outputPath *string,
	annotate bool,
	checkPath *string,
	checkMatches *bool,
) string {
	if checkPath != nil && checkMatches != nil {
		if *checkMatches {
			return fmt.Sprintf("Generated output matches %s", *checkPath)
		}
		return fmt.Sprintf("Generated output drifted from %s", *checkPath)
	}

	suffix := ""
	if annotate {
		suffix = " with annotations"
	}
	if outputPath == nil {
		return fmt.Sprintf("Generated %d variables%s", variableCount, suffix)
	}
	return fmt.Sprintf("Generated %d variables%s to %s", variableCount, suffix, *outputPath)
}

func DoctorResult(
	rootPath string,
	findings []model.Finding,
	suppressedCount int,
	baselineWritten *string,
) string {
	counts := map[string]int{}
	for _, finding := range findings {
		counts[finding.Severity]++
	}
	lines := []string{
		fmt.Sprintf("Doctor root: %s", rootPath),
		fmt.Sprintf("Findings: %d", len(findings)),
		fmt.Sprintf(
			"Summary: %d error, %d warning, %d info",
			counts["error"],
			counts["warning"],
			counts["info"],
		),
	}
	if suppressedCount > 0 {
		lines = append(lines, fmt.Sprintf("Suppressed: %d", suppressedCount))
	}
	if baselineWritten != nil {
		lines = append(lines, fmt.Sprintf("Baseline written: %s", *baselineWritten))
	}
	if len(findings) == 0 {
		lines = append(lines, "No active findings.")
		return strings.Join(lines, "\n")
	}

	for _, severity := range []string{"error", "warning", "info"} {
		scoped := []model.Finding{}
		for _, finding := range findings {
			if finding.Severity == severity {
				scoped = append(scoped, finding)
			}
		}
		if len(scoped) == 0 {
			continue
		}
		lines = append(lines, strings.ToUpper(severity[:1])+severity[1:]+"s:")
		for _, finding := range scoped {
			lines = append(lines, fmt.Sprintf("  %s %s", finding.Code, finding.Details))
		}
	}
	return strings.Join(lines, "\n")
}

func joinStrings(values []string) string {
	if len(values) == 0 {
		return "-"
	}
	return strings.Join(values, ", ")
}
