//go:build windows

package printer

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	winspool             = syscall.NewLazyDLL("winspool.drv")
	procOpenPrinter      = winspool.NewProc("OpenPrinterW")
	procClosePrinter     = winspool.NewProc("ClosePrinter")
	procStartDocPrinter  = winspool.NewProc("StartDocPrinterW")
	procStartPagePrinter = winspool.NewProc("StartPagePrinter")
	procWritePrinter     = winspool.NewProc("WritePrinter")
	procEndPagePrinter   = winspool.NewProc("EndPagePrinter")
	procEndDocPrinter    = winspool.NewProc("EndDocPrinter")
)

// docInfo1 es la estructura DOC_INFO_1W del spooler de Windows.
type docInfo1 struct {
	DocName    *uint16
	OutputFile *uint16
	DataType   *uint16
}

// sendRaw envía los bytes tal cual (modo RAW) a la cola de impresión.
// Así la térmica recibe los comandos ESC/POS sin que el driver los altere.
func sendRaw(name string, data []byte) error {
	if len(data) == 0 {
		return nil
	}

	printerName, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return fmt.Errorf("nombre de impresora inválido: %w", err)
	}

	var handle uintptr
	if ok, winErr := callWin(procOpenPrinter, uintptr(unsafe.Pointer(printerName)), uintptr(unsafe.Pointer(&handle)), 0); !ok {
		if errno, isErrno := winErr.(syscall.Errno); isErrno && errno == 1801 {
			return fmt.Errorf("%w: %q", ErrPrinterNotFound, name)
		}
		return fmt.Errorf("no se pudo abrir la impresora %q: %v", name, winErr)
	}
	defer procClosePrinter.Call(handle)

	docName, _ := syscall.UTF16PtrFromString("Tirilla POS")
	dataType, _ := syscall.UTF16PtrFromString("RAW")
	doc := docInfo1{DocName: docName, DataType: dataType}

	if ok, winErr := callWin(procStartDocPrinter, handle, 1, uintptr(unsafe.Pointer(&doc))); !ok {
		return fmt.Errorf("no se pudo iniciar el trabajo de impresión: %v", winErr)
	}
	defer procEndDocPrinter.Call(handle)

	if ok, winErr := callWin(procStartPagePrinter, handle); !ok {
		return fmt.Errorf("no se pudo iniciar la página: %v", winErr)
	}
	defer procEndPagePrinter.Call(handle)

	var written uint32
	if ok, winErr := callWin(
		procWritePrinter,
		handle,
		uintptr(unsafe.Pointer(&data[0])),
		uintptr(len(data)),
		uintptr(unsafe.Pointer(&written)),
	); !ok {
		return fmt.Errorf("no se pudo enviar el ticket a la impresora: %v", winErr)
	}
	if int(written) != len(data) {
		return fmt.Errorf("la impresora recibió %d de %d bytes", written, len(data))
	}

	return nil
}

func callWin(proc *syscall.LazyProc, args ...uintptr) (bool, error) {
	r1, _, errno := proc.Call(args...)
	if r1 != 0 {
		return true, nil
	}
	if errno == syscall.Errno(0) {
		return false, fmt.Errorf("error desconocido de Windows")
	}
	return false, errno
}
