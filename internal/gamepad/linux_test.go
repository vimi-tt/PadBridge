package gamepad

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadIDFromSysfsDir(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"bustype": "0003\n",
		"vendor":  "0079\n",
		"product": "0006\n",
		"version": "0110\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	vendor, product, version, bustype := readID(dir)
	if vendor != 0x0079 || product != 0x0006 || version != 0x0110 || bustype != 0x0003 {
		t.Fatalf("got (%04x, %04x, %04x, %04x), want (0079, 0006, 0110, 0003)", vendor, product, version, bustype)
	}
}

func TestListGamepadsSmoke(t *testing.T) {
	pads, err := ListGamepads()
	if err != nil {
		t.Fatalf("ListGamepads failed: %v", err)
	}
	for _, p := range pads {
		t.Logf("pad=%s name=%q vidpid=%04x:%04x guid=%s axes=%d buttons=%d",
			p.Path, p.Name, p.VendorID, p.ProductID, p.SDLGUID, p.Axes, p.Buttons)
	}
}
