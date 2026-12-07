//go:build windows

package printer

import (
	"sort"

	"golang.org/x/sys/windows/registry"
)

// installedPrinters lee las impresoras registradas en Windows.
func installedPrinters() []string {
	key, err := registry.OpenKey(
		registry.LOCAL_MACHINE,
		`SYSTEM\CurrentControlSet\Control\Print\Printers`,
		registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE,
	)
	if err != nil {
		return nil
	}
	defer key.Close()

	names, err := key.ReadSubKeyNames(-1)
	if err != nil {
		return nil
	}
	sort.Strings(names)
	return names
}
