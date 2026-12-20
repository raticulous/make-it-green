package main

import "make-it-green/engine"

// CheckPermissions reports whether the system requirements for moving the
// mouse and keeping the computer awake are met.
func (a *App) CheckPermissions() []engine.PermissionCheck { return engine.PermissionChecks() }

// RequestPermission asks the system to grant a missing permission, such as
// the macOS Accessibility prompt.
func (a *App) RequestPermission(key string) { engine.RequestPermission(key) }
