package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

// testCmd represents the test command
var testCmd = &cobra.Command{
	Use:   "test",
	Short: "Run the application tests",
	Long:  `Run the application tests using Go's built-in testing framework.`,
	RunE:  runTest,
}

func init() {
	rootCmd.AddCommand(testCmd)

	// Add flags for test command
	testCmd.Flags().StringP("filter", "f", "", "Run only tests matching the filter pattern")
	testCmd.Flags().StringP("package", "p", "", "Run tests for specific package")
	testCmd.Flags().BoolP("coverage", "c", false, "Generate test coverage report")
	testCmd.Flags().BoolP("verbose", "v", false, "Verbose test output")
	testCmd.Flags().BoolP("parallel", "", true, "Run tests in parallel")
	testCmd.Flags().IntP("count", "", 1, "Run each test n times")
	testCmd.Flags().StringP("timeout", "t", "10m", "Test timeout")
	testCmd.Flags().BoolP("race", "r", false, "Enable race detection")
	testCmd.Flags().BoolP("short", "s", false, "Run only short tests")
	testCmd.Flags().StringP("output", "o", "", "Output format (default, json, verbose)")
	testCmd.Flags().BoolP("failfast", "", false, "Stop on first test failure")
	testCmd.Flags().StringP("tags", "", "", "Build tags to include")
	testCmd.Flags().BoolP("bench", "b", false, "Run benchmarks")
	testCmd.Flags().StringP("benchmem", "", "", "Print memory allocation statistics for benchmarks")
	testCmd.Flags().BoolP("unit", "u", false, "Run only unit tests")
	testCmd.Flags().BoolP("integration", "i", false, "Run only integration tests")
	testCmd.Flags().BoolP("feature", "", false, "Run only feature tests")
}

func runTest(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	filter, _ := cmd.Flags().GetString("filter")
	pkg, _ := cmd.Flags().GetString("package")
	coverage, _ := cmd.Flags().GetBool("coverage")
	verboseTest, _ := cmd.Flags().GetBool("verbose")
	parallel, _ := cmd.Flags().GetBool("parallel")
	count, _ := cmd.Flags().GetInt("count")
	timeout, _ := cmd.Flags().GetString("timeout")
	race, _ := cmd.Flags().GetBool("race")
	short, _ := cmd.Flags().GetBool("short")
	output, _ := cmd.Flags().GetString("output")
	failfast, _ := cmd.Flags().GetBool("failfast")
	tags, _ := cmd.Flags().GetString("tags")
	bench, _ := cmd.Flags().GetBool("bench")
	benchmem, _ := cmd.Flags().GetString("benchmem")
	unit, _ := cmd.Flags().GetBool("unit")
	integration, _ := cmd.Flags().GetBool("integration")
	feature, _ := cmd.Flags().GetBool("feature")

	if verbose {
		printInfo("Running application tests...")
	}

	// Build the test command
	testArgs := []string{"test"}

	// Add package specification
	if pkg != "" {
		testArgs = append(testArgs, pkg)
	} else {
		// Default to all packages
		testArgs = append(testArgs, "./...")
	}

	// Add test type filters
	if unit {
		if filter != "" {
			filter = fmt.Sprintf("(%s).*Unit", filter)
		} else {
			filter = "Unit"
		}
	} else if integration {
		if filter != "" {
			filter = fmt.Sprintf("(%s).*Integration", filter)
		} else {
			filter = "Integration"
		}
	} else if feature {
		if filter != "" {
			filter = fmt.Sprintf("(%s).*Feature", filter)
		} else {
			filter = "Feature"
		}
	}

	// Add filter pattern
	if filter != "" {
		testArgs = append(testArgs, "-run", filter)
	}

	// Add coverage
	if coverage {
		testArgs = append(testArgs, "-cover")
		testArgs = append(testArgs, "-coverprofile=coverage.out")
	}

	// Add verbose output
	if verboseTest {
		testArgs = append(testArgs, "-v")
	}

	// Add parallel execution
	if !parallel {
		testArgs = append(testArgs, "-p", "1")
	}

	// Add count
	if count > 1 {
		testArgs = append(testArgs, "-count", fmt.Sprintf("%d", count))
	}

	// Add timeout
	if timeout != "" {
		testArgs = append(testArgs, "-timeout", timeout)
	}

	// Add race detection
	if race {
		testArgs = append(testArgs, "-race")
	}

	// Add short tests only
	if short {
		testArgs = append(testArgs, "-short")
	}

	// Add output format
	if output == "json" {
		testArgs = append(testArgs, "-json")
	}

	// Add fail fast
	if failfast {
		testArgs = append(testArgs, "-failfast")
	}

	// Add build tags
	if tags != "" {
		testArgs = append(testArgs, "-tags", tags)
	}

	// Add benchmark options
	if bench {
		testArgs = append(testArgs, "-bench", ".")
		if benchmem != "" {
			testArgs = append(testArgs, "-benchmem")
		}
	}

	// Prepare environment
	env := prepareTestEnvironment()

	if verbose {
		printInfo(fmt.Sprintf("Running: go %s", strings.Join(testArgs, " ")))
		if len(env) > 0 {
			printInfo("Test environment variables:")
			for _, envVar := range env {
				printInfo(fmt.Sprintf("  %s", envVar))
			}
		}
	}

	// Execute the test command
	goCmd := exec.Command("go", testArgs...)
	goCmd.Env = append(os.Environ(), env...)
	goCmd.Stdout = os.Stdout
	goCmd.Stderr = os.Stderr

	err := goCmd.Run()

	// Handle test results
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			exitCode := exitError.ExitCode()
			if exitCode == 1 {
				printError("Some tests failed")
			} else {
				printError(fmt.Sprintf("Test execution failed with exit code %d", exitCode))
			}
		} else {
			printError(fmt.Sprintf("Failed to run tests: %v", err))
		}
		return err
	}

	printSuccess("All tests passed!")

	// Generate coverage report if requested
	if coverage {
		if err := generateCoverageReport(verbose); err != nil {
			printWarning(fmt.Sprintf("Failed to generate coverage report: %v", err))
		}
	}

	return nil
}

func prepareTestEnvironment() []string {
	var env []string

	// Set test environment
	env = append(env, "APP_ENV=testing")

	// Set test database if not already set
	if os.Getenv("DB_DATABASE") == "" {
		env = append(env, "DB_DATABASE=golaravel_test")
	}

	// Disable debug mode for cleaner test output
	env = append(env, "APP_DEBUG=false")

	// Set test cache driver
	env = append(env, "CACHE_DRIVER=array")

	// Set test session driver
	env = append(env, "SESSION_DRIVER=array")

	// Set test queue driver
	env = append(env, "QUEUE_CONNECTION=sync")

	// Set test mail driver
	env = append(env, "MAIL_MAILER=array")

	return env
}

func generateCoverageReport(verbose bool) error {
	if verbose {
		printInfo("Generating coverage report...")
	}

	// Check if coverage file exists
	if _, err := os.Stat("coverage.out"); os.IsNotExist(err) {
		return fmt.Errorf("coverage file not found")
	}

	// Generate HTML coverage report
	htmlCmd := exec.Command("go", "tool", "cover", "-html=coverage.out", "-o", "coverage.html")
	if err := htmlCmd.Run(); err != nil {
		return fmt.Errorf("failed to generate HTML coverage report: %w", err)
	}

	// Get coverage percentage
	funcCmd := exec.Command("go", "tool", "cover", "-func=coverage.out")
	output, err := funcCmd.Output()
	if err != nil {
		return fmt.Errorf("failed to get coverage percentage: %w", err)
	}

	// Parse coverage percentage from output
	lines := strings.Split(string(output), "\n")
	if len(lines) > 0 {
		lastLine := lines[len(lines)-2] // Last line is usually empty
		if strings.Contains(lastLine, "total:") {
			parts := strings.Fields(lastLine)
			if len(parts) >= 3 {
				percentage := parts[len(parts)-1]
				printSuccess(fmt.Sprintf("Test coverage: %s", percentage))
			}
		}
	}

	// Create coverage directory if it doesn't exist
	coverageDir := filepath.Join("storage", "coverage")
	if err := os.MkdirAll(coverageDir, 0755); err == nil {
		// Move coverage files to storage directory
		os.Rename("coverage.out", filepath.Join(coverageDir, "coverage.out"))
		os.Rename("coverage.html", filepath.Join(coverageDir, "coverage.html"))

		if verbose {
			printInfo(fmt.Sprintf("Coverage report saved to: %s", filepath.Join(coverageDir, "coverage.html")))
		}
	}

	return nil
}

// Helper function to check if Go is installed
func checkGoInstallation() error {
	_, err := exec.LookPath("go")
	if err != nil {
		return fmt.Errorf("Go is not installed or not in PATH")
	}
	return nil
}

// Helper function to get test files count
func getTestFilesCount() (int, error) {
	count := 0

	err := filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if strings.HasSuffix(path, "_test.go") {
			count++
		}

		return nil
	})

	return count, err
}
