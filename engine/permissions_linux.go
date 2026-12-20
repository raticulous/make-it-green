package engine

import (
	"os"
	"os/exec"
)

func permissionChecks() []PermissionCheck {
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		ok := false
		detail := "Install ydotool, add your user to the input group, and run: systemctl --user enable --now ydotool"
		if _, err := exec.LookPath("ydotool"); err == nil {
			if f, err := os.OpenFile("/dev/uinput", os.O_WRONLY, 0); err == nil {
				f.Close()
				ok = true
				detail = "ydotool can move the mouse."
			} else {
				detail = "ydotool is installed, but /dev/uinput is not writable. Add your user to the input group."
			}
		}
		return []PermissionCheck{{Key: "ydotool", Name: "Mouse control (ydotool)", OK: ok, Detail: detail}}
	}
	ok := false
	detail := "Install xdotool to let Make It Green move the mouse."
	if _, err := exec.LookPath("xdotool"); err == nil {
		ok = true
		detail = "xdotool can move the mouse."
	}
	return []PermissionCheck{{Key: "xdotool", Name: "Mouse control (xdotool)", OK: ok, Detail: detail}}
}

func requestPermission(string) {}
