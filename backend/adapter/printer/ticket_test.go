package printer

import (
	"bytes"
	"strings"
	"testing"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
)

func testOrder() domain.Order {
	return domain.Order{
		ID:          7,
		Time:        "7:30 PM",
		Delivery:    "Domicilio",
		Client:      "Juan Pérez",
		Phone:       "3001234567",
		Addr:        "Calle 12 #4-56, barrio Centro",
		Pay:         "Efectivo",
		Total:       59000,
		DeliveryFee: 5000,
		Items: []domain.OrderItem{
			{Name: "Pizza Jamón", Size: "M · Extras: Queso=1000; Tocineta=0", Qty: 2, Total: 54000, Borde: true},
			{Name: "Coca-Cola 1.5 L", Size: "Litro y medio", Qty: 1, Total: 8000},
		},
	}
}

func TestTicketTextMuestraAdicionales(t *testing.T) {
	text := TicketText(testOrder())

	for _, want := range []string{
		"2 x Pizza Jamón (M)",
		"+ Borde de queso",
		"+ Queso ($1.000)",
		"+ Tocineta",
		"TOTAL",
		"Domicilio",
		"$59.000",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("el ticket no contiene %q:\n%s", want, text)
		}
	}
}

func TestTicketRespetaAnchoDeLinea(t *testing.T) {
	order := testOrder()
	order.Items[0].Name = "Hamburguesa Súper Especial Margarita's con papas y salsa de la casa"

	for _, line := range strings.Split(TicketText(order), "\n") {
		if n := runeLen(line); n > lineWidth {
			t.Errorf("línea de %d columnas (máx %d): %q", n, lineWidth, line)
		}
	}
}

func TestTicketBytesTieneComandosEscPos(t *testing.T) {
	data := TicketBytes(testOrder())

	if !bytes.HasPrefix(data, escInit) {
		t.Error("el ticket debe iniciar con el comando de inicialización ESC @")
	}
	if !bytes.HasSuffix(data, escCut) {
		t.Error("el ticket debe terminar con el comando de corte")
	}
}

func TestFormatoCOP(t *testing.T) {
	cases := map[float64]string{
		0:       "$0",
		999:     "$999",
		1000:    "$1.000",
		54000:   "$54.000",
		1234567: "$1.234.567",
	}
	for value, want := range cases {
		if got := formatCOP(value); got != want {
			t.Errorf("formatCOP(%v) = %q, esperaba %q", value, got, want)
		}
	}
}

func TestCP850Acentos(t *testing.T) {
	got := toCP850("Jamón ñandú")
	want := []byte{'J', 'a', 'm', 0xA2, 'n', ' ', 0xA4, 'a', 'n', 'd', 0xA3}
	if !bytes.Equal(got, want) {
		t.Errorf("toCP850 = % X, esperaba % X", got, want)
	}
}
