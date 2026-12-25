//go:build windows

package printer

import "testing"

func TestRFCOMMReturnsUnprefixedCOMPort(t *testing.T) {
	for _, port := range []string{"COM4", "COM10", "COM12"} {
		c, err := EstablishRFCOMM(port, 1, nil)
		if err != nil || c.DevicePath != port {
			t.Fatalf("port %q returned %#v, %v", port, c, err)
		}
	}
}
