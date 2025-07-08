package commands

import (
	"github.com/rusman-plat-d/golaravel/internal/framework"
)

// Kernel registers all application commands
type Kernel struct {
	*framework.ConsoleKernel
}

// NewKernel creates a new command kernel
func NewKernel(app *framework.Application) *Kernel {
	consoleKernel := framework.NewConsoleKernel(app)

	kernel := &Kernel{
		ConsoleKernel: consoleKernel,
	}

	// Register all commands
	kernel.registerCommands()

	return kernel
}

// registerCommands registers all application commands
func (k *Kernel) registerCommands() {
	// Register make commands
	k.RegisterCommand(NewMakeControllerCommand())

	// Add more commands here as they are created
	// k.RegisterCommand(NewMakeModelCommand())
	// k.RegisterCommand(NewMakeMiddlewareCommand())
	// k.RegisterCommand(NewMakeServiceCommand())
}

// DefineSchedule defines the command schedule
func (k *Kernel) DefineSchedule() {
	_ = k.Schedule()

	// Example scheduled commands
	// schedule.Command("inspire").Daily()
	// schedule.Command("queue:work").EveryMinute()

	// Example scheduled callbacks
	// schedule.Call(func() error {
	//     // Custom cleanup logic
	//     return nil
	// }).Daily().At("02:00")
}
