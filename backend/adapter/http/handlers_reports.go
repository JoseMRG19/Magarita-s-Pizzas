package httpadapter

import (
	"database/sql"
	"encoding/base64"
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
)

func (s *Server) handleDailySummary(w http.ResponseWriter, r *http.Request, _ domain.User) {
	date, err := parseDate(r.URL.Query().Get("date"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	summary, err := s.useCase.GetDailySummary(date)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (s *Server) handleExportCSV(w http.ResponseWriter, r *http.Request, admin domain.User) {
	date, err := parseDate(r.URL.Query().Get("date"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	orders, err := s.useCase.GetOrders()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="cierre_%s.csv"`, date))
	_, _ = w.Write([]byte("\ufeff"))

	writer := csv.NewWriter(w)
	_ = writer.Write([]string{"Fecha", "Hora", "Pedido", "Cliente", "Entrega", "Dirección/Nota", "Pago", "Estado", "Mesero", "Productos", "Domicilio", "Total cobrado"})
	salesTotal := 0.0
	deliveryTotal := 0.0
	count := 0
	for _, order := range orders {
		if operationalDayFromCreatedAt(order.CreatedAt) != date {
			continue
		}
		products := order.Total - order.DeliveryFee
		if products < 0 {
			products = 0
		}
		salesTotal += products
		deliveryTotal += order.DeliveryFee
		count++
		_ = writer.Write([]string{
			date,
			order.Time,
			fmt.Sprintf("#%04d", order.ID),
			order.Client,
			order.Delivery,
			order.Addr,
			order.Pay,
			order.Status,
			order.UserName,
			strconv.FormatFloat(products, 'f', 0, 64),
			strconv.FormatFloat(order.DeliveryFee, 'f', 0, 64),
			strconv.FormatFloat(order.Total, 'f', 0, 64),
		})
	}
	_ = writer.Write([]string{"", "", "", "", "", "", "", fmt.Sprintf("TOTAL VENTAS (%d pedidos)", count), "", strconv.FormatFloat(salesTotal, 'f', 0, 64), strconv.FormatFloat(deliveryTotal, 'f', 0, 64), strconv.FormatFloat(salesTotal+deliveryTotal, 'f', 0, 64)})
	_ = writer.Write([]string{"", "", "", "", "", "", "", "GANANCIA DEL DÍA (sin domicilios)", "", strconv.FormatFloat(salesTotal, 'f', 0, 64), "", ""})
	_ = writer.Write([]string{"", "", "", "", "", "", "", "DOMICILIOS COBRADOS (separado)", "", "", strconv.FormatFloat(deliveryTotal, 'f', 0, 64), ""})
	writer.Flush()
	s.audit(admin.ID, "report.export", fmt.Sprintf("Cierre de caja %s exportado (%d pedidos)", date, count))
}

func (s *Server) handlePrintTicket(w http.ResponseWriter, r *http.Request, _ domain.User) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id <= 0 {
		http.Error(w, "id de pedido requerido", http.StatusBadRequest)
		return
	}
	order, err := s.useCase.GetOrderByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "pedido no encontrado", http.StatusNotFound)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var b strings.Builder
	fmt.Fprintf(&b, "MARGARITA'S PIZZAS\n")
	fmt.Fprintf(&b, "Sabanagrande, Atlantico\n")
	fmt.Fprintf(&b, "PEDIDO #%04d  %s\n", order.ID, order.Time)
	b.WriteString("--------------------------------\n")
	fmt.Fprintf(&b, "Entrega: %s\n", order.Delivery)
	fmt.Fprintf(&b, "Cliente: %s\n", order.Client)
	if order.Phone != "" {
		fmt.Fprintf(&b, "Tel: %s\n", order.Phone)
	}
	if order.Addr != "" {
		fmt.Fprintf(&b, "Dir/Nota: %s\n", order.Addr)
	}
	fmt.Fprintf(&b, "Pago: %s\n", order.Pay)
	b.WriteString("--------------------------------\n")
	for _, item := range order.Items {
		fmt.Fprintf(&b, "%dx %s (%s)\n", item.Qty, item.Name, item.Size)
		if item.Borde {
			b.WriteString("   + Borde de queso\n")
		}
		fmt.Fprintf(&b, "   %s\n", formatCOP(item.Total))
	}
	if order.Delivery == "Domicilio" && order.DeliveryFee > 0 {
		b.WriteString("--------------------------------\n")
		fmt.Fprintf(&b, "Domicilio: %s\n", formatCOP(order.DeliveryFee))
	}
	b.WriteString("--------------------------------\n")
	fmt.Fprintf(&b, "TOTAL: %s\n", formatCOP(order.Total))
	b.WriteString("--------------------------------\n")
	b.WriteString("Gracias por su compra!\n")

	text := b.String()
	escpos := "\x1b@" + text + "\n\n\n\x1dV\x00"
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"order_id":      order.ID,
		"text":          text,
		"escpos_base64": base64.StdEncoding.EncodeToString([]byte(escpos)),
	})
}

func formatCOP(value float64) string {
	return "$" + strconv.FormatFloat(value, 'f', 0, 64)
}

// --- Auditoría y ventas ---
