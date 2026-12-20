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

static int axBundleID(char *buf, int len) {
	CFBundleRef bundle = CFBundleGetMainBundle();
	if (!bundle) return 0;
	CFStringRef id = CFBundleGetIdentifier(bundle);
	if (!id) return 0;
	return CFStringGetCString(id, buf, len, kCFStringEncodingUTF8) ? 1 : 0;
}
*/
import "C"

import (
	"os/exec"
	"unsafe"
)

func permissionChecks() []PermissionCheck {
	ok := C.axTrusted(0) != 0
	detail := "Turn on Make It Green in System Settings → Privacy & Security → Accessibility so it can move the mouse. If it is not listed, click + to add it from Applications."
	if ok {
		detail = "Make It Green is allowed to move the mouse."
	}
	return []PermissionCheck{{Key: "accessibility", Name: "Accessibility", OK: ok, Detail: detail}}
}

// resetAccessibility removes this app's TCC row so a stale code requirement from
// an older build cannot leave the System Settings switch on while access is denied.
func resetAccessibility() {
	buf := make([]byte, 256)
	if C.axBundleID((*C.char)(unsafe.Pointer(&buf[0])), C.int(len(buf))) == 0 {
		return
	}
	id := C.GoString((*C.char)(unsafe.Pointer(&buf[0])))
	if id == "" {
		return
	}
	_ = exec.Command("tccutil", "reset", "Accessibility", id).Run()
}

func requestPermission(key string) {
	if key != "accessibility" || C.axTrusted(0) != 0 {
		return
	}
	resetAccessibility()
	C.axTrusted(1) // shows the macOS Accessibility prompt
}
