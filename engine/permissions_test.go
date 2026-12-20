package engine

import "testing"

func TestPermissionChecks(t *testing.T) {
	checks := PermissionChecks()
	if len(checks) == 0 {
		t.Fatal("no permission checks returned")
	}
	for _, c := range checks {
		if c.Key == "" || c.Name == "" || c.Detail == "" {
			t.Errorf("incomplete check: %+v", c)
		}
	}
	RequestPermission("does-not-exist")
}
