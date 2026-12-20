package engine

// PermissionCheck is one system requirement Make It Green needs to keep working.
type PermissionCheck struct {
	Key    string `json:"key"`
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

// PermissionChecks reports whether the requirements for this platform are met.
func PermissionChecks() []PermissionCheck { return permissionChecks() }

// RequestPermission asks the OS to grant a missing permission. Platforms that
// need none, and permissions that are already granted, do nothing.
func RequestPermission(key string) { requestPermission(key) }
