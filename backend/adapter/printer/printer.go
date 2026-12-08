// Package printer envía tirillas ESC/POS a una impresora térmica de Windows.
package printer

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
)

const defaultPrinterName = "POS-80"

// ErrPrinterNotFound indica que Windows no tiene instalada una impresora con ese nombre.
var ErrPrinterNotFound = errors.New("no hay una impresora con ese nombre en Windows")

// Printer representa la impresora configurada para el POS.
type Printer struct {
	// Name es el nombre resuelto al iniciar (variable de entorno, archivo o por defecto).
	Name string
	// Source describe de dónde salió ese nombre.
	Source string
}

// New resuelve el nombre de la impresora:
//  1. Variable de entorno MP_PRINTER.
//  2. Archivo impresora.txt junto al ejecutable (o en la carpeta actual).
//  3. "POS-80" por defecto.
//
// El nombre guardado desde el panel de administración tiene prioridad y se
// resuelve en la capa HTTP contra la base de datos.
func New() *Printer {
	name, source := resolveName()
	return &Printer{Name: name, Source: source}
}

// Print arma el ticket y lo manda directo al spooler de Windows.
func (p *Printer) Print(printerName string, order domain.Order) error {
	name := p.pick(printerName)
	if err := sendRaw(name, TicketBytes(order)); err != nil {
		return withInstalledHint(err, name)
	}
	return nil
}

// PrintTest envía una tirilla corta para verificar que la impresora responde.
func (p *Printer) PrintTest(printerName string) error {
	name := p.pick(printerName)
	if err := sendRaw(name, TestTicket(name)); err != nil {
		return withInstalledHint(err, name)
	}
	return nil
}

// Installed devuelve los nombres de las impresoras registradas en Windows.
func Installed() []string {
	return installedPrinters()
}

func (p *Printer) pick(printerName string) string {
	if name := strings.TrimSpace(printerName); name != "" {
		return name
	}
	return p.Name
}

// withInstalledHint agrega la lista de impresoras disponibles cuando el nombre
// configurado no existe, para que sea fácil corregirlo desde el panel.
func withInstalledHint(err error, name string) error {
	if !errors.Is(err, ErrPrinterNotFound) {
		return err
	}

	list := Installed()
	if len(list) == 0 {
		return fmt.Errorf("%w. No hay impresoras instaladas en Windows", err)
	}
	return fmt.Errorf("%w. Impresoras instaladas: %s", err, strings.Join(list, ", "))
}

func resolveName() (string, string) {
	if name := strings.TrimSpace(os.Getenv("MP_PRINTER")); name != "" {
		return name, "variable de entorno"
	}

	for _, path := range configPaths() {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if name := firstLine(string(data)); name != "" {
			return name, "archivo impresora.txt"
		}
	}

	return defaultPrinterName, "valor por defecto"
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
