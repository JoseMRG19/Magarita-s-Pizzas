// Package printer envía tirillas ESC/POS a una impresora térmica de Windows.
package printer

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
)

const defaultPrinterName = "POS-80"

// Printer representa la impresora configurada para el POS.
type Printer struct {
	Name string
}

// New resuelve el nombre de la impresora:
//  1. Variable de entorno MP_PRINTER.
//  2. Archivo impresora.txt junto al ejecutable (o en la carpeta actual).
//  3. "POS-80" por defecto.
func New() *Printer {
	return &Printer{Name: resolveName()}
}

// Print arma el ticket y lo manda directo al spooler de Windows.
func (p *Printer) Print(order domain.Order) error {
	return sendRaw(p.Name, TicketBytes(order))
}

func resolveName() string {
	if name := strings.TrimSpace(os.Getenv("MP_PRINTER")); name != "" {
		return name
	}

	for _, path := range configPaths() {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if name := firstLine(string(data)); name != "" {
			return name
		}
	}

	return defaultPrinterName
}

func configPaths() []string {
	paths := []string{"impresora.txt"}
	if exe, err := os.Executable(); err == nil {
		if p := filepath.Join(filepath.Dir(exe), "impresora.txt"); p != paths[0] {
			paths = append(paths, p)
		}
	}
	return paths
}

func firstLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		return line
	}
	return ""
}
