//go:build !windows

package printer

import "errors"

// sendRaw solo está implementado para Windows: el POS se distribuye como .exe.
func sendRaw(name string, data []byte) error {
	return errors.New("la impresión directa solo está disponible en Windows")
}
