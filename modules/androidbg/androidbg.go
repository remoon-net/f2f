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
	// IgnoringBatteryOptimizations reports whether Android exempts the app
	// from battery optimizations (MIUI/HyperOS: 省电策略 无限制).
	IgnoringBatteryOptimizations() bool
	// OpenBatterySettings opens the system battery optimization screen for
	// the app (MIUI/HyperOS: 省电策略), reporting false when it cannot.
	OpenBatterySettings() bool
	// OpenAutoStartSettings opens the vendor's auto-start screen (MIUI/HyperOS:
	// 自启动管理), reporting false when the system has none.
	OpenAutoStartSettings() bool
}
