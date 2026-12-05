package reg

import (
	"fmt"
	"testing"
)

func TestCanonicalPath(t *testing.T) {
	for _, input := range []string{Advanced, `hkcu:\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced`} {
		got, err := CanonicalPath(input)
		if err != nil || got != Advanced {
			t.Errorf("CanonicalPath(%q) = %q, %v; want %q", input, got, err, Advanced)
		}
	}
	for _, input := range []string{`HKLM\Software`, `HKCU`, `HKCU\`, `HKCU\\Software`, `HKCU\..\Software`, `HKCU\Software/Test`, "HKCU\\Soft\x00ware"} {
		if _, err := CanonicalPath(input); err == nil {
			t.Errorf("CanonicalPath(%q) unexpectedly succeeded", input)
		}
	}
}

func TestNeedsAdmin(t *testing.T) {
	wrapped := fmt.Errorf("registry write: %w", errAccessDenied)
	if !NeedsAdmin(Advanced, wrapped) || NeedsAdmin(`HKLM\Software`, wrapped) || NeedsAdmin(Advanced, nil) {
		t.Fatal("only access-denied errors against HKCU should suggest elevation")
	}
}
