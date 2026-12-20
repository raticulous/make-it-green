package engine

func permissionChecks() []PermissionCheck {
	return []PermissionCheck{{
		Key:    "mouse_control",
		Name:   "Mouse control",
		OK:     true,
		Detail: "Windows lets Make It Green move the mouse without extra permissions.",
	}}
}

func requestPermission(string) {}
