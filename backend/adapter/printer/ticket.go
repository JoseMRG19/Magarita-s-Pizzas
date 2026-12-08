package printer

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
)

// Ancho de línea para papel térmico de 80 mm (fuente A: 48 columnas).
const lineWidth = 48

// Los adicionales viajan codificados dentro del campo Size (ver utils/extras.ts).
const extrasMark = " · Extras: "

var (
	escInit    = []byte{0x1B, 0x40}
	escAlignL  = []byte{0x1B, 0x61, 0x00}
	escBoldOn  = []byte{0x1B, 0x45, 0x01}
	escBoldOff = []byte{0x1B, 0x45, 0x00}
	escFeed    = []byte{0x1B, 0x64, 0x03} // avanza 3 líneas
	escCut     = []byte{0x1D, 0x56, 0x42, 0x00}
)

type extra struct {
	Name   string
	Amount float64
}

// TicketText arma la tirilla en texto plano (UTF-8) de 48 columnas.
func TicketText(o domain.Order) string {
	var b strings.Builder

	center := func(s string) {
		b.WriteString(padCenter(s, lineWidth))
		b.WriteByte('\n')
	}
	rule := func(ch string) {
		b.WriteString(strings.Repeat(ch, lineWidth))
		b.WriteByte('\n')
	}
	field := func(label, value string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		text := label + ": " + value
		for _, line := range wrapText(text, lineWidth) {
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}
	row := func(left, right string) {
		writeRow(&b, left, right)
	}

	center("MARGARITA'S PIZZAS")
	center("Sabanagrande, Atlantico")
	center(fmt.Sprintf("PEDIDO #%04d  -  %s", o.ID, o.Time))
	rule("=")

	field("Entrega", o.Delivery)
	field("Cliente", o.Client)
	field("Tel", o.Phone)
	field("Dir/Nota", o.Addr)
	field("Pago", o.Pay)
	rule("-")

	for _, it := range o.Items {
		base, extras := decodeItemSize(it.Size)
		left := fmt.Sprintf("%d x %s", it.Qty, it.Name)
		if strings.TrimSpace(base) != "" {
			left += " (" + base + ")"
		}
		row(left, formatCOP(it.Total))

		if it.Borde {
			b.WriteString("   + Borde de queso\n")
		}
		for _, ex := range extras {
			line := "   + " + ex.Name
			if ex.Amount > 0 {
				line += " (" + formatCOP(ex.Amount) + ")"
			}
			b.WriteString(line)
			b.WriteByte('\n')
		}
	}

	if o.Delivery == "Domicilio" && o.DeliveryFee > 0 {
		rule("-")
		row("Domicilio", formatCOP(o.DeliveryFee))
	}

	rule("-")
	row("TOTAL", formatCOP(o.Total))
	rule("=")
	center("Gracias por su compra!")

	return b.String()
}

// TicketBytes devuelve la tirilla lista para enviar a una térmica ESC/POS.
func TicketBytes(o domain.Order) []byte {
	return escposFromText(TicketText(o))
}

// TestTicket arma una tirilla corta para verificar la impresora.
func TestTicket(printerName string) []byte {
	return escposFromText(TestTicketText(printerName))
}

// TestTicketText es la versión en texto de la tirilla de prueba.
func TestTicketText(printerName string) string {
	name := strings.TrimSpace(printerName)
	if name == "" {
		name = "(sin nombre)"
	}

	var b strings.Builder
	b.WriteString(padCenter("MARGARITA'S PIZZAS", lineWidth))
	b.WriteByte('\n')
	b.WriteString(padCenter("PRUEBA DE IMPRESORA", lineWidth))
	b.WriteByte('\n')
	b.WriteString(strings.Repeat("=", lineWidth))
	b.WriteByte('\n')
	for _, line := range wrapText("Impresora: "+name, lineWidth) {
		b.WriteString(line)
		b.WriteByte('\n')
	}
	b.WriteString("Fecha: " + time.Now().Format("2006-01-02 15:04"))
	b.WriteByte('\n')
	b.WriteString(strings.Repeat("-", lineWidth))
	b.WriteByte('\n')
	b.WriteString(padCenter("Si lees esto, la impresora funciona.", lineWidth))
	b.WriteByte('\n')
	b.WriteString(padCenter("Gracias por su compra!", lineWidth))
	b.WriteByte('\n')

	return b.String()
}

func escposFromText(text string) []byte {
	text = strings.TrimRight(text, "\n")

	out := make([]byte, 0, len(text)+64)
	out = append(out, escInit...)
	out = append(out, escAlignL...)

	for i, line := range strings.Split(text, "\n") {
		bold := i == 0 || strings.HasPrefix(line, "TOTAL")
		if bold {
			out = append(out, escBoldOn...)
		}
		out = append(out, toCP850(line)...)
		out = append(out, '\n')
		if bold {
			out = append(out, escBoldOff...)
		}
	}

	out = append(out, escFeed...)
	out = append(out, escCut...)
	return out
}

func writeRow(b *strings.Builder, left, right string) {
	right = strings.TrimSpace(right)
	leftWidth := lineWidth - runeLen(right) - 1
	if leftWidth < 1 {
		leftWidth = 1
	}

	parts := wrapText(left, leftWidth)
	if len(parts) == 0 {
		parts = []string{""}
	}
	for _, p := range parts[:len(parts)-1] {
		b.WriteString(p)
		b.WriteByte('\n')
	}

	last := parts[len(parts)-1]
	pad := lineWidth - runeLen(last) - runeLen(right)
	if pad < 1 {
		pad = 1
	}
	b.WriteString(last)
	b.WriteString(strings.Repeat(" ", pad))
	b.WriteString(right)
	b.WriteByte('\n')
}

func padCenter(s string, width int) string {
	n := runeLen(s)
	if n >= width {
		return truncate(s, width)
	}
	left := (width - n) / 2
	return strings.Repeat(" ", left) + s
}

func wrapText(s string, width int) []string {
	if width < 1 {
		width = 1
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return []string{""}
	}

	var lines []string
	current := ""
	for _, word := range words {
		for runeLen(word) > width {
			chunk := takeRunes(word, width)
			word = word[len(chunk):]
			if current != "" {
				lines = append(lines, current)
				current = ""
			}
			lines = append(lines, chunk)
		}
		switch {
		case current == "":
			current = word
		case runeLen(current)+1+runeLen(word) <= width:
			current += " " + word
		default:
			lines = append(lines, current)
			current = word
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

func truncate(s string, width int) string {
	if runeLen(s) <= width {
		return s
	}
	if width <= 1 {
		return "."
	}
	return takeRunes(s, width-1) + "."
}

func takeRunes(s string, n int) string {
	runes := []rune(s)
	if n >= len(runes) {
		return s
	}
	return string(runes[:n])
}

func runeLen(s string) int {
	return len([]rune(s))
}

func decodeItemSize(size string) (string, []extra) {
	idx := strings.Index(size, extrasMark)
	if idx < 0 {
		return size, nil
	}

	base := size[:idx]
	var extras []extra
	for _, part := range strings.Split(size[idx+len(extrasMark):], "; ") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		eq := strings.LastIndex(part, "=")
		if eq <= 0 {
			extras = append(extras, extra{Name: part})
			continue
		}
		name := strings.TrimSpace(part[:eq])
		if name == "" {
			name = "Adicional"
		}
		amount, err := strconv.ParseFloat(strings.TrimSpace(part[eq+1:]), 64)
		if err != nil {
			amount = 0
		}
		extras = append(extras, extra{Name: name, Amount: amount})
	}
	return base, extras
}

func formatCOP(value float64) string {
	n := int64(math.Round(value))
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	raw := strconv.FormatInt(n, 10)

	var b strings.Builder
	for i, c := range raw {
		if i > 0 && (len(raw)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	return sign + "$" + b.String()
}

// toCP850 convierte el texto a la página de códigos que entienden las térmicas.
func toCP850(s string) []byte {
	var out []byte
	for _, r := range s {
		if r < 128 {
			out = append(out, byte(r))
			continue
		}
		if code, ok := cp850Special[r]; ok {
			out = append(out, code)
			continue
		}
		out = append(out, '?')
	}
	return out
}

var cp850Special = map[rune]byte{
	'á': 0xA0, 'é': 0x82, 'í': 0xA1, 'ó': 0xA2, 'ú': 0xA3,
	'ñ': 0xA4, 'Ñ': 0xA5, 'ü': 0x81, 'Ü': 0x9A,
	'Á': 0xB5, 'É': 0x90, 'Í': 0xD6, 'Ó': 0xE0, 'Ú': 0xE9,
	'¿': 0xA8, '¡': 0xAD, '°': 0xF8, 'ª': 0xA6, 'º': 0xA7,
	'’': '\'', '‘': '\'', '“': '"', '”': '"',
	'–': '-', '—': '-', '…': 0x2E,
}
