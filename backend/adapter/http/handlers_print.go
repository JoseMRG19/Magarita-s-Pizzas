package httpadapter

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	printerpkg "github.com/JoseMRG19/Magarita-s-Pizzas/backend/adapter/printer"
	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
)

const printerSettingKey = "printer_name"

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
	if err := s.printer.Print(name, order); err != nil {
		s.audit(user.ID, "order.print_error", fmt.Sprintf("No se pudo imprimir el pedido #%04d. Motivo: %v", order.ID, err))
		writeJSON(w, http.StatusBadGateway, map[string]interface{}{
			"success": false,
			"printer": name,
			"error":   err.Error(),
		})
		return
	}

	s.audit(user.ID, "order.print", fmt.Sprintf("Se imprimió el pedido #%04d en la impresora %s", order.ID, name))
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
	s.audit(admin.ID, "settings.printer", "Se configuró la impresora principal: "+name)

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
