// Package androidbg is a native module: on Android it runs a foreground
// service with a persistent notification so the local servers stay
// reachable while the app is in the background.
package androidbg

// Keeper keeps the app process alive in the background.
//
//mygo:native
type Keeper interface {
	// Start starts (or updates) the foreground service.
	Start(title, text string) error
	// Stop stops the foreground service.
	Stop() error
}
