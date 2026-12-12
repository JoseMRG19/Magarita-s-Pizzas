package httpadapter

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
	"github.com/xuri/excelize/v2"
)

const (
	xlRed    = "C5281F"
	xlGold   = "E2A93B"
	xlGoldDk = "A66A00"
	xlGreen  = "1FA855"
	xlDark   = "2A1D17"
	xlCream  = "FFF7E6"
	xlCream2 = "FFFCF5"
	xlLine   = "E8DCC4"
	xlMuted  = "7A6A5A"
	xlBlue   = "1D64C2"
	xlTotal  = "FFF3D6"
)

const xlMoneyFormat = `"$"#,##0`

type reportStyles struct {
	title, subtitle, section, head, cell, cellAlt, money, moneyAlt       int
	totalLabel, totalMoney, greenLabel, greenMoney, goldLabel, goldMoney int
	note, link, kpiLabel, kpiRed, kpiGreen, kpiGold                      int
}

type methodTotal struct {
	products float64
	delivery float64
	count    int
}

func (s *Server) handleExportExcel(w http.ResponseWriter, r *http.Request, admin domain.User) {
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
	cashDay, err := s.useCase.GetCashDay(date)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	dayOrders := make([]domain.Order, 0)
	totals := map[string]methodTotal{
		"Efectivo":      {},
		"Transferencia": {},
		"Tarjeta":       {},
	}
	for _, order := range orders {
		if operationalDayFromCreatedAt(order.CreatedAt) != date {
			continue
		}
		dayOrders = append(dayOrders, order)
		products := order.Total - order.DeliveryFee
		if products < 0 {
			products = 0
		}
		method := exportMethod(order.Pay)
		current := totals[method]
		current.products += products
		current.delivery += order.DeliveryFee
		current.count++
		totals[method] = current
	}

	file := excelize.NewFile()
	defer func() { _ = file.Close() }()
	styles := newReportStyles(file)

	const summarySheet = "Resumen"
	const ordersSheet = "Pedidos"
	const expensesSheet = "Gastos"

	_ = file.SetSheetName("Sheet1", summarySheet)
	_, _ = file.NewSheet(ordersSheet)
	_, _ = file.NewSheet(expensesSheet)

	writeSummarySheet(file, styles, summarySheet, date, cashDay, totals)
	writeOrdersSheet(file, styles, ordersSheet, dayOrders)
	writeExpensesSheet(file, styles, expensesSheet, cashDay)

	if index, err := file.GetSheetIndex(summarySheet); err == nil {
		file.SetActiveSheet(index)
	}

	buffer, err := file.WriteToBuffer()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	filename := fmt.Sprintf("cierre_%s.xlsx", date)
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	_, _ = w.Write(buffer.Bytes())
	s.audit(admin.ID, "report.export", fmt.Sprintf("Se descargó el cierre del día %s en Excel (%d pedidos)", date, len(dayOrders)))
}

func newReportStyles(file *excelize.File) reportStyles {
	must := func(style *excelize.Style) int {
		id, err := file.NewStyle(style)
		if err != nil {
			panic(err)
		}
		return id
	}
	thin := []excelize.Border{
		{Type: "left", Color: xlLine, Style: 1},
		{Type: "right", Color: xlLine, Style: 1},
		{Type: "top", Color: xlLine, Style: 1},
		{Type: "bottom", Color: xlLine, Style: 1},
	}
	money := xlMoneyFormat
	baseFont := &excelize.Font{Size: 10.5, Color: xlDark}

	var styles reportStyles
	styles.title = must(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 18, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{xlRed}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	styles.subtitle = must(&excelize.Style{
		Font:      &excelize.Font{Italic: true, Size: 10.5, Color: xlMuted},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	styles.section = must(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11.5, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{xlDark}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", Indent: 1},
	})
	styles.head = must(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: xlDark},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{xlGold}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Border:    thin,
	})
	styles.cell = must(&excelize.Style{
		Font:      baseFont,
		Alignment: &excelize.Alignment{Vertical: "center"},
		Border:    thin,
	})
	styles.cellAlt = must(&excelize.Style{
		Font:      baseFont,
		Fill:      excelize.Fill{Type: "pattern", Color: []string{xlCream2}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center"},
		Border:    thin,
	})
	styles.money = must(&excelize.Style{
		Font:         baseFont,
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:       thin,
		NumFmt:       164,
		CustomNumFmt: &money,
	})
	styles.moneyAlt = must(&excelize.Style{
		Font:         baseFont,
		Fill:         excelize.Fill{Type: "pattern", Color: []string{xlCream2}, Pattern: 1},
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:       thin,
		NumFmt:       164,
		CustomNumFmt: &money,
	})
	styles.totalLabel = must(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10.5, Color: xlDark},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{xlTotal}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center"},
		Border:    thin,
	})
	styles.totalMoney = must(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 10.5, Color: xlDark},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{xlTotal}, Pattern: 1},
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:       thin,
		NumFmt:       164,
		CustomNumFmt: &money,
	})
	styles.greenLabel = must(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{xlGreen}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center", Indent: 1},
		Border:    thin,
	})
	styles.greenMoney = must(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 11, Color: "FFFFFF"},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{xlGreen}, Pattern: 1},
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:       thin,
		NumFmt:       164,
		CustomNumFmt: &money,
	})
	styles.goldLabel = must(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11, Color: xlDark},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{xlGold}, Pattern: 1},
		Alignment: &excelize.Alignment{Vertical: "center", Indent: 1},
		Border:    thin,
	})
	styles.goldMoney = must(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 11, Color: xlDark},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{xlGold}, Pattern: 1},
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:       thin,
		NumFmt:       164,
		CustomNumFmt: &money,
	})
	styles.note = must(&excelize.Style{
		Font:      &excelize.Font{Italic: true, Size: 9, Color: xlMuted},
		Alignment: &excelize.Alignment{Vertical: "center", WrapText: true},
	})
	styles.link = must(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: xlBlue, Underline: "single"},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})
	styles.kpiLabel = must(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 8.5, Color: xlMuted},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{xlCream}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border: []excelize.Border{
			{Type: "left", Color: xlLine, Style: 1},
			{Type: "right", Color: xlLine, Style: 1},
			{Type: "top", Color: xlLine, Style: 1},
		},
	})
	styles.kpiRed = must(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 19, Color: xlRed},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{xlCream}, Pattern: 1},
		Alignment:    &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:       thin,
		NumFmt:       164,
		CustomNumFmt: &money,
	})
	styles.kpiGreen = must(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 19, Color: xlGreen},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{xlCream}, Pattern: 1},
		Alignment:    &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:       thin,
		NumFmt:       164,
		CustomNumFmt: &money,
	})
	styles.kpiGold = must(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 19, Color: xlGoldDk},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{xlCream}, Pattern: 1},
		Alignment:    &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:       thin,
		NumFmt:       164,
		CustomNumFmt: &money,
	})
	return styles
}

func writeSummarySheet(file *excelize.File, styles reportStyles, sheet, date string, cash domain.CashDay, totals map[string]methodTotal) {
	_ = file.SetColWidth(sheet, "A", "A", 28)
	_ = file.SetColWidth(sheet, "B", "B", 16)
	_ = file.SetColWidth(sheet, "C", "C", 19)
	_ = file.SetColWidth(sheet, "D", "D", 17)
	_ = file.SetColWidth(sheet, "E", "E", 19)
	_ = file.SetColWidth(sheet, "F", "F", 17)

	mergeCellValue(file, sheet, "A1", "F1", "MARGARITA'S PIZZAS", styles.title)
	prettyDate := date
	if parsed, err := time.Parse("2006-01-02", date); err == nil {
		prettyDate = parsed.Format("02/01/2006")
	}
	mergeCellValue(file, sheet, "A2", "F2", "Cierre del día — "+prettyDate, styles.subtitle)
	_ = file.SetRowHeight(sheet, 1, 42)
	_ = file.SetRowHeight(sheet, 2, 22)

	_ = file.SetCellValue(sheet, "A3", "👉 Ver detalle de pedidos")
	_ = file.SetCellStyle(sheet, "A3", "A3", styles.link)
	_ = file.SetCellHyperLink(sheet, "A3", "Pedidos!A1", "Location")
	_ = file.SetCellValue(sheet, "C3", "👉 Ver gastos y pagos")
	_ = file.SetCellStyle(sheet, "C3", "C3", styles.link)
	_ = file.SetCellHyperLink(sheet, "C3", "Gastos!A1", "Location")
	_ = file.SetRowHeight(sheet, 3, 22)

	salesTotal := 0.0
	for _, total := range totals {
		salesTotal += total.products
	}

	mergeCellValue(file, sheet, "A4", "B4", "VENTAS DEL DÍA", styles.kpiLabel)
	mergeCellValue(file, sheet, "C4", "D4", "DINERO DISPONIBLE", styles.kpiLabel)
	mergeCellValue(file, sheet, "E4", "F4", "GANANCIA DEL DÍA", styles.kpiLabel)
	mergeCellValue(file, sheet, "A5", "B5", salesTotal, styles.kpiRed)
	mergeCellValue(file, sheet, "C5", "D5", cash.BalanceTotal, styles.kpiGreen)
	mergeCellValue(file, sheet, "E5", "F5", cash.NetProfit, styles.kpiGold)
	_ = file.SetRowHeight(sheet, 4, 18)
	_ = file.SetRowHeight(sheet, 5, 34)
	_ = file.SetRowHeight(sheet, 6, 8)

	ventasSpans := [][2]string{{"A", "B"}, {"C", "C"}, {"D", "D"}, {"E", "F"}}
	expenseSpans := [][2]string{{"A", "B"}, {"C", "C"}, {"D", "E"}, {"F", "F"}}

	row := 7
	sectionRow(file, sheet, row, "VENTAS POR MÉTODO DE PAGO", styles.section)
	row++
	mergedRow(file, sheet, row, ventasSpans,
		[]any{"Método de pago", "Productos", "Domicilios", "Total"},
		[]int{styles.head, styles.head, styles.head, styles.head})
	row++

	methods := []string{"Efectivo", "Transferencia", "Tarjeta"}
	for index, method := range methods {
		total := totals[method]
		cellStyle := styles.cell
		moneyStyle := styles.money
		if index%2 == 1 {
			cellStyle = styles.cellAlt
			moneyStyle = styles.moneyAlt
		}
		mergedRow(file, sheet, row, ventasSpans, []any{
			method,
			total.products,
			total.delivery,
			total.products + total.delivery,
		}, []int{cellStyle, moneyStyle, moneyStyle, moneyStyle})
		row++
	}

	totalProducts := 0.0
	totalDelivery := 0.0
	for _, total := range totals {
		totalProducts += total.products
		totalDelivery += total.delivery
	}
	mergedRow(file, sheet, row, ventasSpans,
		[]any{"TOTAL", totalProducts, totalDelivery, totalProducts + totalDelivery},
		[]int{styles.totalLabel, styles.totalMoney, styles.totalMoney, styles.totalMoney})
	row += 2

	sectionRow(file, sheet, row, "CAJA DEL DÍA", styles.section)
	row++
	mergedRow(file, sheet, row, ventasSpans,
		[]any{"Concepto", "Efectivo", "Online", "Total"},
		[]int{styles.head, styles.head, styles.head, styles.head})
	row++

	cashRows := []struct {
		label  string
		cash   float64
		online float64
		total  float64
	}{
		{"Base inicial", cash.BaseCash, cash.BaseOnline, cash.BaseCash + cash.BaseOnline},
		{"Dinero agregado durante el día", cash.ExtraBaseCash, cash.ExtraBaseOnline, cash.ExtraBaseCash + cash.ExtraBaseOnline},
		{"Ventas de productos", cash.SalesCash, cash.SalesOnline, cash.SalesTotal},
		{"Domicilios cobrados", cash.DeliveryCash, cash.DeliveryOnline, cash.DeliveryTotal},
	}
	for index, item := range cashRows {
		cellStyle := styles.cell
		moneyStyle := styles.money
		if index%2 == 1 {
			cellStyle = styles.cellAlt
			moneyStyle = styles.moneyAlt
		}
		mergedRow(file, sheet, row, ventasSpans, []any{item.label, item.cash, item.online, item.total},
			[]int{cellStyle, moneyStyle, moneyStyle, moneyStyle})
		row++
	}

	mergedRow(file, sheet, row, ventasSpans, []any{
		"TOTAL QUE ENTRÓ",
		cash.CollectedCash,
		cash.CollectedOnline,
		cash.CollectedCash + cash.CollectedOnline,
	}, []int{styles.totalLabel, styles.totalMoney, styles.totalMoney, styles.totalMoney})
	row++

	expenseSpansShort := [][2]string{{"A", "D"}, {"E", "F"}}
	expensesList := []struct {
		label string
		value float64
	}{
		{"Gastos de insumos", cash.SuppliesTotal},
		{"Pagos a trabajadores", cash.WorkersTotal},
		{"Otros gastos", cash.OtherTotal},
	}
	for index, item := range expensesList {
		cellStyle := styles.cell
		moneyStyle := styles.money
		if index%2 == 1 {
			cellStyle = styles.cellAlt
			moneyStyle = styles.moneyAlt
		}
		mergedRow(file, sheet, row, expenseSpansShort, []any{item.label, item.value},
			[]int{cellStyle, moneyStyle})
		row++
	}
	mergedRow(file, sheet, row, expenseSpansShort, []any{"TOTAL GASTOS", cash.ExpensesTotal},
		[]int{styles.totalLabel, styles.totalMoney})
	row++

	mergedRow(file, sheet, row, [][2]string{{"A", "D"}, {"E", "F"}},
		[]any{"SALDO DISPONIBLE", cash.BalanceTotal},
		[]int{styles.greenLabel, styles.greenMoney})
	row++
	mergedRow(file, sheet, row, [][2]string{{"A", "D"}, {"E", "F"}},
		[]any{"GANANCIA DEL DÍA", cash.NetProfit},
		[]int{styles.goldLabel, styles.goldMoney})
	row += 2

	expenses := expenseMovements(cash.Movements)
	if len(expenses) > 0 {
		sectionRow(file, sheet, row, "GASTOS Y PAGOS DEL DÍA", styles.section)
		row++
		mergedRow(file, sheet, row, expenseSpans,
			[]any{"Tipo", "Trabajador", "Descripción", "Valor"},
			[]int{styles.head, styles.head, styles.head, styles.head})
		row++
		for index, movement := range expenses {
			cellStyle := styles.cell
			moneyStyle := styles.money
			if index%2 == 1 {
				cellStyle = styles.cellAlt
				moneyStyle = styles.moneyAlt
			}
			mergedRow(file, sheet, row, expenseSpans, []any{
				cashKindLabel(movement.Kind),
				movement.WorkerName,
				movement.Description,
				movement.Amount,
			}, []int{cellStyle, cellStyle, cellStyle, moneyStyle})
			row++
		}
		mergedRow(file, sheet, row, [][2]string{{"A", "E"}, {"F", "F"}},
			[]any{"TOTAL GASTOS", cash.ExpensesTotal},
			[]int{styles.totalLabel, styles.totalMoney})
		row += 2
	} else {
		mergeCellValue(file, sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row),
			"No se registraron gastos ni pagos hoy.", styles.note)
		row += 2
	}

	mergeCellValue(file, sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row),
		"El saldo disponible es el dinero que debería haber al final del día (incluye la base inicial). "+
			"La ganancia es lo que quedó de las ventas después de restar los gastos. "+
			"Los domicilios se cobran aparte y no cuentan como ganancia.",
		styles.note)
	_ = file.SetRowHeight(sheet, row, 32)

	// Gráfico simple para ver rápido cómo se repartieron las ventas.
	chartRow := row + 2
	_ = file.AddChart(sheet, fmt.Sprintf("A%d", chartRow), &excelize.Chart{
		Type: excelize.Col,
		Series: []excelize.ChartSeries{
			{
				Name:       fmt.Sprintf("'%s'!$C$8", sheet),
				Categories: fmt.Sprintf("'%s'!$A$9:$A$11", sheet),
				Values:     fmt.Sprintf("'%s'!$C$9:$C$11", sheet),
				Fill:       excelize.Fill{Type: "pattern", Color: []string{xlRed}, Pattern: 1},
			},
		},
		Title: excelize.ChartTitle{
			Paragraph: []excelize.RichTextRun{{Text: "Ventas por método de pago", Font: &excelize.Font{Bold: true, Size: 12, Color: xlDark}}},
		},
		Legend: excelize.ChartLegend{Position: "none"},
		PlotArea: excelize.ChartPlotArea{
			ShowVal: true,
			NumFmt:  excelize.ChartNumFmt{CustomNumFmt: "$#,##0"},
		},
		Dimension: excelize.ChartDimension{Width: 720, Height: 320},
	})

	_ = file.SetSheetView(sheet, 0, &excelize.ViewOptions{
		ShowGridLines: boolPointer(false),
		ZoomScale:     floatPointer(100),
	})
	_ = file.SetSheetProps(sheet, &excelize.SheetPropsOptions{
		FitToPage:   boolPointer(true),
		TabColorRGB: stringPointer(xlRed),
	})
	_ = file.SetPageLayout(sheet, &excelize.PageLayoutOptions{
		Orientation: stringPointer("portrait"),
		FitToWidth:  intPointer(1),
		FitToHeight: intPointer(0),
	})
}

func writeOrdersSheet(file *excelize.File, styles reportStyles, sheet string, orders []domain.Order) {
	headers := []string{"Pedido", "Hora", "Cliente", "Entrega", "Dirección / Nota", "Pago", "Productos", "Domicilio", "Total cobrado"}
	headRow(file, sheet, 1, headers, styles.head)
	_ = file.SetRowHeight(sheet, 1, 24)

	widths := []float64{10, 9, 24, 12, 28, 14, 14, 12, 15}
	columns := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I"}
	for index, width := range widths {
		_ = file.SetColWidth(sheet, columns[index], columns[index], width)
	}

	productsTotal := 0.0
	deliveryTotal := 0.0
	row := 2
	for _, order := range orders {
		products := order.Total - order.DeliveryFee
		if products < 0 {
			products = 0
		}
		productsTotal += products
		deliveryTotal += order.DeliveryFee

		cellStyle := styles.cell
		moneyStyle := styles.money
		if row%2 == 0 {
			cellStyle = styles.cellAlt
			moneyStyle = styles.moneyAlt
		}
		writeRow(file, sheet, row, []any{
			fmt.Sprintf("#%04d", order.ID),
			order.Time,
			order.Client,
			order.Delivery,
			order.Addr,
			exportMethod(order.Pay),
			products,
			order.DeliveryFee,
			order.Total,
		}, []int{cellStyle, cellStyle, cellStyle, cellStyle, cellStyle, cellStyle, moneyStyle, moneyStyle, moneyStyle})
		row++
	}

	if len(orders) == 0 {
		mergeCellValue(file, sheet, "A2", "I2", "No hay pedidos para este día.", styles.note)
	} else {
		mergeCellValue(file, sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row),
			fmt.Sprintf("TOTAL VENTAS (%d pedidos)", len(orders)), styles.totalLabel)
		_ = file.SetCellValue(sheet, fmt.Sprintf("G%d", row), productsTotal)
		_ = file.SetCellValue(sheet, fmt.Sprintf("H%d", row), deliveryTotal)
		_ = file.SetCellValue(sheet, fmt.Sprintf("I%d", row), productsTotal+deliveryTotal)
		_ = file.SetCellStyle(sheet, fmt.Sprintf("G%d", row), fmt.Sprintf("I%d", row), styles.totalMoney)
		_ = file.SetRowHeight(sheet, row, 22)
		_ = file.AutoFilter(sheet, fmt.Sprintf("A1:I%d", row-1), nil)
	}

	_ = file.SetPanes(sheet, &excelize.Panes{
		Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft",
	})
	_ = file.SetSheetView(sheet, 0, &excelize.ViewOptions{
		ShowGridLines: boolPointer(false),
		ZoomScale:     floatPointer(100),
	})
	_ = file.SetSheetProps(sheet, &excelize.SheetPropsOptions{
		TabColorRGB: stringPointer(xlGold),
	})
	_ = file.SetPageLayout(sheet, &excelize.PageLayoutOptions{
		Orientation: stringPointer("landscape"),
		FitToWidth:  intPointer(1),
	})
}

func writeExpensesSheet(file *excelize.File, styles reportStyles, sheet string, cash domain.CashDay) {
	headers := []string{"Tipo", "Trabajador", "Descripción", "Valor"}
	headRow(file, sheet, 1, headers, styles.head)
	_ = file.SetRowHeight(sheet, 1, 24)
	_ = file.SetColWidth(sheet, "A", "A", 22)
	_ = file.SetColWidth(sheet, "B", "B", 22)
	_ = file.SetColWidth(sheet, "C", "C", 40)
	_ = file.SetColWidth(sheet, "D", "D", 16)

	expenses := expenseMovements(cash.Movements)
	row := 2
	for index, movement := range expenses {
		cellStyle := styles.cell
		moneyStyle := styles.money
		if index%2 == 1 {
			cellStyle = styles.cellAlt
			moneyStyle = styles.moneyAlt
		}
		writeRow(file, sheet, row, []any{
			cashKindLabel(movement.Kind),
			movement.WorkerName,
			movement.Description,
			movement.Amount,
		}, []int{cellStyle, cellStyle, cellStyle, moneyStyle})
		row++
	}

	if len(expenses) == 0 {
		mergeCellValue(file, sheet, "A2", "D2", "No se registraron gastos ni pagos hoy.", styles.note)
	} else {
		mergeCellValue(file, sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("C%d", row), "TOTAL GASTOS", styles.totalLabel)
		_ = file.SetCellValue(sheet, fmt.Sprintf("D%d", row), cash.ExpensesTotal)
		_ = file.SetCellStyle(sheet, fmt.Sprintf("D%d", row), fmt.Sprintf("D%d", row), styles.totalMoney)
		_ = file.SetRowHeight(sheet, row, 22)
		_ = file.AutoFilter(sheet, fmt.Sprintf("A1:D%d", row-1), nil)
	}

	_ = file.SetPanes(sheet, &excelize.Panes{
		Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft",
	})
	_ = file.SetSheetView(sheet, 0, &excelize.ViewOptions{
		ShowGridLines: boolPointer(false),
		ZoomScale:     floatPointer(100),
	})
	_ = file.SetSheetProps(sheet, &excelize.SheetPropsOptions{
		TabColorRGB: stringPointer(xlGreen),
	})
	_ = file.SetPageLayout(sheet, &excelize.PageLayoutOptions{
		Orientation: stringPointer("portrait"),
		FitToWidth:  intPointer(1),
	})
}

func expenseMovements(movements []domain.CashMovement) []domain.CashMovement {
	expenses := make([]domain.CashMovement, 0, len(movements))
	for index := len(movements) - 1; index >= 0; index-- {
		if movements[index].Kind == domain.CashKindBaseIn {
			continue
		}
		expenses = append(expenses, movements[index])
	}
	return expenses
}

func exportMethod(pay string) string {
	switch strings.ToLower(strings.TrimSpace(pay)) {
	case "efectivo":
		return "Efectivo"
	case "tarjeta":
		return "Tarjeta"
	default:
		return "Transferencia"
	}
}

func headRow(file *excelize.File, sheet string, row int, values []string, style int) {
	for index, value := range values {
		cell, _ := excelize.CoordinatesToCellName(index+1, row)
		_ = file.SetCellValue(sheet, cell, value)
		_ = file.SetCellStyle(sheet, cell, cell, style)
	}
}

func writeRow(file *excelize.File, sheet string, row int, values []any, styles []int) {
	for index, value := range values {
		cell, _ := excelize.CoordinatesToCellName(index+1, row)
		_ = file.SetCellValue(sheet, cell, value)
		if index < len(styles) && styles[index] != 0 {
			_ = file.SetCellStyle(sheet, cell, cell, styles[index])
		}
	}
}

// mergedRow escribe una fila cuyas columnas están agrupadas (por ejemplo A:B).
// Así las tablas ocupan todo el ancho de la hoja y se ven alineadas.
func mergedRow(file *excelize.File, sheet string, row int, spans [][2]string, values []any, styles []int) {
	for index, span := range spans {
		start := fmt.Sprintf("%s%d", span[0], row)
		end := fmt.Sprintf("%s%d", span[1], row)
		mergeCellValue(file, sheet, start, end, values[index], styles[index])
	}
	_ = file.SetRowHeight(sheet, row, 20)
}

func sectionRow(file *excelize.File, sheet string, row int, title string, style int) {
	mergeCellValue(file, sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), title, style)
	_ = file.SetRowHeight(sheet, row, 24)
}

func mergeCellValue(file *excelize.File, sheet, start, end string, value any, style int) {
	_ = file.MergeCell(sheet, start, end)
	_ = file.SetCellValue(sheet, start, value)
	_ = file.SetCellStyle(sheet, start, end, style)
}

func boolPointer(value bool) *bool        { return &value }
func intPointer(value int) *int           { return &value }
func floatPointer(value float64) *float64 { return &value }
func stringPointer(value string) *string  { return &value }
