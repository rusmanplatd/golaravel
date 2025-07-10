package main

import (
	"fmt"
	"regexp"
	"strings"
)

func main() {
	input := `@if($user->isActive())Active@endif`
	directiveName := "if"

	// Test different regex patterns
	patterns := []string{
		// Original pattern
		fmt.Sprintf(`@%s(?:\s*\(([^)]*(?:\([^)]*\)[^)]*)*)\))?`, directiveName),
		// Better pattern for nested parentheses
		fmt.Sprintf(`@%s(?:\s*\(([^)]*(?:\([^)]*\)[^)]*)*)\))?`, directiveName),
		// Simpler pattern
		fmt.Sprintf(`@%s(?:\s*\(([^)]+)\))?`, directiveName),
		// Pattern that handles balanced parentheses
		fmt.Sprintf(`@%s(?:\s*\(([^()]*(?:\([^()]*\)[^()]*)*)\))?`, directiveName),
	}

	for i, pattern := range patterns {
		fmt.Printf("\n=== Pattern %d ===\n", i+1)
		fmt.Printf("Pattern: %s\n", pattern)

		re := regexp.MustCompile(pattern)
		matches := re.FindAllStringSubmatch(input, -1)

		for j, match := range matches {
			fmt.Printf("Match %d: %v\n", j, match)
			if len(match) > 1 {
				fmt.Printf("  Args: '%s'\n", match[1])
			}
		}

		// Test replacement
		result := re.ReplaceAllStringFunc(input, func(match string) string {
			submatch := re.FindStringSubmatch(match)
			var args string
			if len(submatch) > 1 && submatch[1] != "" {
				args = strings.TrimSpace(submatch[1])
			}
			return fmt.Sprintf("{{if %s}}", args)
		})

		fmt.Printf("Result: %s\n", result)
	}
}
