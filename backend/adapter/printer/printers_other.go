//go:build !windows

package printer

func installedPrinters() []string {
	return nil
}
