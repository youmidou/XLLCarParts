package modules

// ModuleBase implements a default component for Component.
type ModuleBase struct{}

// Init was called to initialize the component.
func (c *ModuleBase) Init() error {
	return nil
}

// AfterInit was called after the component is initialized.
func (c *ModuleBase) AfterInit() {}

// BeforeShutdown was called before the component to shutdown.
func (c *ModuleBase) BeforeShutdown() {}

// Shutdown was called to shutdown the component.
func (c *ModuleBase) Shutdown() error {
	return nil
}
