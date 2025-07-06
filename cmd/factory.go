package cmd

import (
	"fmt"
	"strconv"

	factoryService "github.com/rusman-plat-d/golaravel/internal/factories"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/spf13/cobra"
)

var factoryCmd = &cobra.Command{
	Use:   "factory",
	Short: "Factory management commands",
	Long:  "Manage model factories for testing and seeding data.",
}

var factorySeedCmd = &cobra.Command{
	Use:   "seed",
	Short: "Seed database using factories",
	Long:  "Seed the database with test data using model factories.",
	RunE:  runFactorySeed,
}

var factoryValidateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate all factories",
	Long:  "Validate that all registered factories are properly configured.",
	RunE:  runFactoryValidate,
}

var factoryListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all registered factories",
	Long:  "List all registered model factories.",
	RunE:  runFactoryList,
}

var factoryTestCmd = &cobra.Command{
	Use:   "test [factory] [count]",
	Short: "Test a specific factory",
	Long:  "Test a specific factory by creating instances without saving to database.",
	Args:  cobra.RangeArgs(1, 2),
	RunE:  runFactoryTest,
}

var factoryResetCmd = &cobra.Command{
	Use:   "reset",
	Short: "Reset factory data",
	Long:  "Remove all data created by factories (useful for testing).",
	RunE:  runFactoryReset,
}

func init() {
	rootCmd.AddCommand(factoryCmd)
	factoryCmd.AddCommand(factorySeedCmd)
	factoryCmd.AddCommand(factoryValidateCmd)
	factoryCmd.AddCommand(factoryListCmd)
	factoryCmd.AddCommand(factoryTestCmd)
	factoryCmd.AddCommand(factoryResetCmd)

	// Add flags
	factorySeedCmd.Flags().BoolP("force", "f", false, "Force seeding even if data exists")
	factoryTestCmd.Flags().StringP("state", "s", "", "Test factory with specific state")
	factoryTestCmd.Flags().BoolP("raw", "r", false, "Show raw attributes instead of creating instances")
	factoryResetCmd.Flags().BoolP("confirm", "c", false, "Confirm reset operation")
}

func runFactorySeed(cmd *cobra.Command, args []string) error {
	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to create application: %w", err)
	}

	if err := app.Bootstrap(); err != nil {
		return fmt.Errorf("failed to bootstrap application: %w", err)
	}

	// Get factory service
	factoryServiceInstance, err := app.Make("factory.service")
	if err != nil {
		return fmt.Errorf("failed to get factory service: %w", err)
	}

	service := factoryServiceInstance.(*factoryService.FactoryService)

	force, _ := cmd.Flags().GetBool("force")
	if force {
		printInfo("Force seeding enabled - resetting existing data")
		if err := service.Reset(); err != nil {
			printWarning(fmt.Sprintf("Failed to reset data: %v", err))
		}
	}

	printInfo("Starting factory seeding...")
	if err := service.Seed(); err != nil {
		return fmt.Errorf("failed to seed database: %w", err)
	}

	printSuccess("Database seeded successfully using factories")
	return nil
}

func runFactoryValidate(cmd *cobra.Command, args []string) error {
	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to create application: %w", err)
	}

	if err := app.Bootstrap(); err != nil {
		return fmt.Errorf("failed to bootstrap application: %w", err)
	}

	// Get factory service
	factoryServiceInstance, err := app.Make("factory.service")
	if err != nil {
		return fmt.Errorf("failed to get factory service: %w", err)
	}

	service := factoryServiceInstance.(*factoryService.FactoryService)

	printInfo("Validating factories...")
	if err := service.ValidateFactories(); err != nil {
		printError(fmt.Sprintf("Factory validation failed: %v", err))
		return err
	}

	factoryNames := service.GetFactoryNames()
	printSuccess(fmt.Sprintf("All %d factories validated successfully:", len(factoryNames)))
	for _, name := range factoryNames {
		fmt.Printf("  ✓ %s\n", name)
	}

	return nil
}

func runFactoryList(cmd *cobra.Command, args []string) error {
	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to create application: %w", err)
	}

	if err := app.Bootstrap(); err != nil {
		return fmt.Errorf("failed to bootstrap application: %w", err)
	}

	// Get factory service
	factoryServiceInstance, err := app.Make("factory.service")
	if err != nil {
		return fmt.Errorf("failed to get factory service: %w", err)
	}

	service := factoryServiceInstance.(*factoryService.FactoryService)

	factoryNames := service.GetFactoryNames()
	if len(factoryNames) == 0 {
		printWarning("No factories registered")
		return nil
	}

	printInfo(fmt.Sprintf("Registered factories (%d):", len(factoryNames)))
	for i, name := range factoryNames {
		fmt.Printf("  %d. %s\n", i+1, name)
	}

	return nil
}

func runFactoryTest(cmd *cobra.Command, args []string) error {
	factoryName := args[0]
	count := 1

	if len(args) > 1 {
		var err error
		count, err = strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("invalid count: %s", args[1])
		}
	}

	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to create application: %w", err)
	}

	if err := app.Bootstrap(); err != nil {
		return fmt.Errorf("failed to bootstrap application: %w", err)
	}

	// Get factory service
	factoryServiceInstance, err := app.Make("factory.service")
	if err != nil {
		return fmt.Errorf("failed to get factory service: %w", err)
	}

	service := factoryServiceInstance.(*factoryService.FactoryService)

	state, _ := cmd.Flags().GetString("state")
	raw, _ := cmd.Flags().GetBool("raw")

	printInfo(fmt.Sprintf("Testing factory: %s (count: %d)", factoryName, count))

	var result interface{}
	var resultErr error

	if raw {
		// Get raw attributes
		if count == 1 {
			if state != "" {
				factory, exists := service.Get(factoryName)
				if !exists {
					return fmt.Errorf("factory %s not found", factoryName)
				}
				result, resultErr = factory.State(state).Raw()
			} else {
				result, resultErr = service.Raw(factoryName)
			}
		} else {
			factory, exists := service.Get(factoryName)
			if !exists {
				return fmt.Errorf("factory %s not found", factoryName)
			}
			factoryInstance := factory.Count(count)
			if state != "" {
				factoryInstance = factoryInstance.State(state)
			}
			result, resultErr = factoryInstance.Raw()
		}
	} else {
		// Create instances without saving
		if count == 1 {
			if state != "" {
				result, resultErr = service.MakeWithState(factoryName, state)
			} else {
				result, resultErr = service.Make(factoryName)
			}
		} else {
			if state != "" {
				factory, exists := service.Get(factoryName)
				if !exists {
					return fmt.Errorf("factory %s not found", factoryName)
				}
				result, resultErr = factory.Count(count).State(state).Make()
			} else {
				result, resultErr = service.MakeMany(factoryName, count)
			}
		}
	}

	if resultErr != nil {
		return fmt.Errorf("failed to test factory: %w", resultErr)
	}

	printSuccess("Factory test completed successfully")

	// Print result summary
	if raw {
		fmt.Printf("Raw attributes generated for %s factory\n", factoryName)
	} else {
		fmt.Printf("Instances created for %s factory\n", factoryName)
	}

	if count > 1 {
		fmt.Printf("Generated %d instances\n", count)
	}

	if state != "" {
		fmt.Printf("State applied: %s\n", state)
	}

	// Use the result to avoid unused variable warning
	_ = result

	return nil
}

func runFactoryReset(cmd *cobra.Command, args []string) error {
	confirm, _ := cmd.Flags().GetBool("confirm")
	if !confirm {
		printWarning("This will delete all factory-generated data from the database.")
		printWarning("Use --confirm flag to proceed.")
		return nil
	}

	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to create application: %w", err)
	}

	if err := app.Bootstrap(); err != nil {
		return fmt.Errorf("failed to bootstrap application: %w", err)
	}

	// Get factory service
	factoryServiceInstance, err := app.Make("factory.service")
	if err != nil {
		return fmt.Errorf("failed to get factory service: %w", err)
	}

	service := factoryServiceInstance.(*factoryService.FactoryService)

	printInfo("Resetting factory data...")
	if err := service.Reset(); err != nil {
		return fmt.Errorf("failed to reset factory data: %w", err)
	}

	printSuccess("Factory data reset successfully")
	return nil
}
