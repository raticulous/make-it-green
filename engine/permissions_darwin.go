package engine

/*
#cgo LDFLAGS: -framework ApplicationServices
#include <ApplicationServices/ApplicationServices.h>

static int axTrusted(int prompt) {
	if (!prompt) return AXIsProcessTrusted() ? 1 : 0;
	const void *keys[] = { kAXTrustedCheckOptionPrompt };
	const void *values[] = { kCFBooleanTrue };
	CFDictionaryRef options = CFDictionaryCreate(kCFAllocatorDefault, keys, values, 1,
		&kCFTypeDictionaryKeyCallBacks, &kCFTypeDictionaryValueCallBacks);
	if (!options) return AXIsProcessTrusted() ? 1 : 0;
	Boolean trusted = AXIsProcessTrustedWithOptions(options);
	CFRelease(options);
	return trusted ? 1 : 0;
}
*/
import "C"

func permissionChecks() []PermissionCheck {
	ok := C.axTrusted(0) != 0
	detail := "Turn on Make It Green in System Settings → Privacy & Security → Accessibility so it can move the mouse."
	if ok {
		detail = "Make It Green is allowed to move the mouse."
	}
	return []PermissionCheck{{Key: "accessibility", Name: "Accessibility", OK: ok, Detail: detail}}
}

func requestPermission(key string) {
	if key != "accessibility" || C.axTrusted(0) != 0 {
		return
	}
	C.axTrusted(1) // shows the macOS Accessibility prompt
}
