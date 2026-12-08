package httpadapter

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	printerpkg "github.com/JoseMRG19/Magarita-s-Pizzas/backend/adapter/printer"
	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
)

const printerSettingKey = "printer_name"

// simulatorPrinterName activa el modo de prueba: en vez de enviar bytes a una
// impresora física, la tirilla se guarda en la carpeta "tickets" del PC.
const simulatorPrinterName = "SIMULADOR"

func isSimulator(name string) bool {
	return strings.EqualFold(strings.TrimSpace(name), simulatorPrinterName)
}

// ticketDir devuelve dónde se guardan las tirillas del modo de prueba.
func ticketDir() string {
	if dir := strings.TrimSpace(os.Getenv("MP_TICKET_DIR")); dir != "" {
		return dir
	}
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(exe), "tickets")
	}
	return "tickets"
}

type printOrderRequest struct {
	ID int `json:"id"`
}

// handlePrintOrder manda el ticket directo a la impresora configurada en el PC.
// Funciona igual desde cualquier teléfono: solo llega la petición por HTTP.
func (s *Server) handlePrintOrder(w http.ResponseWriter, r *http.Request, user domain.User) {
	var body printOrderRequest
	if !decodeJSON(w, r, &body) {
		return
	}
	if body.ID <= 0 {
		http.Error(w, "id de pedido requerido", http.StatusBadRequest)
		return
	}

	order, err := s.useCase.GetOrderByID(body.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "pedido no encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	name, _ := s.configuredPrinterName()
	if isSimulator(name) {
		path, err := printerpkg.WriteToFile(ticketDir(), order)
		if err != nil {
			s.audit(user.ID, "order.print_error", fmt.Sprintf("Pedido #%d: %v", order.ID, err))
			writeJSON(w, http.StatusBadGateway, map[string]interface{}{
				"success": false,
				"printer": name,
				"error":   "no se pudo guardar la tirilla de prueba: " + err.Error(),
			})
			return
		}
		s.audit(user.ID, "order.print_test", fmt.Sprintf("Pedido #%d guardado en %s", order.ID, path))
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"success": true,
			"printer": name,
			"file":    path,
		})
		return
	}
	if err := s.printer.Print(name, order); err != nil {
		s.audit(user.ID, "order.print_error", fmt.Sprintf("Pedido #%d: %v", order.ID, err))
		writeJSON(w, http.StatusBadGateway, map[string]interface{}{
			"success": false,
			"printer": name,
			"error":   err.Error(),
		})
		return
	}

	s.audit(user.ID, "order.print", fmt.Sprintf("Pedido #%d impreso en %s", order.ID, name))
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"printer": name,
	})
}

// --- Configuración de la impresora (solo admin) ---

type PrinterSettings struct {
	Name      string   `json:"name"`
	Source    string   `json:"source"`
	Installed []string `json:"installed"`
}

// configuredPrinterName devuelve el nombre guardado desde el panel de admin.
// Si no hay nada guardado usa lo resuelto al iniciar (entorno, archivo o defecto).
func (s *Server) configuredPrinterName() (string, string) {
	if raw, err := s.useCase.GetSetting(printerSettingKey); err == nil {
		if name := strings.TrimSpace(raw); name != "" {
			return name, "panel de administración"
		}
	}
	return s.printer.Name, s.printer.Source
}

func (s *Server) printerSettings() PrinterSettings {
	name, source := s.configuredPrinterName()
	return PrinterSettings{
		Name:      name,
		Source:    source,
		Installed: printerpkg.Installed(),
	}
}

func (s *Server) handleGetPrinterSettings(w http.ResponseWriter, r *http.Request, _ domain.User) {
	writeJSON(w, http.StatusOK, s.printerSettings())
}

func (s *Server) handleSetPrinterSettings(w http.ResponseWriter, r *http.Request, admin domain.User) {
	var body struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}

	name := strings.TrimSpace(body.Name)
	if name == "" {
		http.Error(w, "escribe el nombre de la impresora", http.StatusBadRequest)
		return
	}

	if err := s.useCase.SetSetting(printerSettingKey, name); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.audit(admin.ID, "settings.printer", "Impresora configurada: "+name)

	writeJSON(w, http.StatusOK, s.printerSettings())
}

func (s *Server) handleTestPrinter(w http.ResponseWriter, r *http.Request, _ domain.User) {
	var body struct {
		Name string `json:"name"`
	}
	if r.ContentLength != 0 && !decodeJSON(w, r, &body) {
		return
	}

	name := strings.TrimSpace(body.Name)
	if name == "" {
		name, _ = s.configuredPrinterName()
	}

	if isSimulator(name) {
		path, err := printerpkg.WriteTestToFile(ticketDir(), name)
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]interface{}{
				"success": false,
				"printer": name,
				"error":   "no se pudo guardar la tirilla de prueba: " + err.Error(),
			})
			return
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"success": true,
			"printer": name,
			"file":    path,
		})
		return
	}

	if err := s.printer.PrintTest(name); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]interface{}{
			"success": false,
			"printer": name,
			"error":   err.Error(),
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"printer": name,
	})
}
