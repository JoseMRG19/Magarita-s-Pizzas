package httpadapter

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"strings"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
)

// --- Configuración ---

type BordePrices struct {
	P  float64 `json:"P"`
	S  float64 `json:"S"`
	M  float64 `json:"M"`
	L  float64 `json:"L"`
	XL float64 `json:"XL"`
}

func defaultBordePrices() BordePrices {
	return BordePrices{P: 8000, S: 12000, M: 15000, L: 17000, XL: 20000}
}

func (s *Server) getBordePrices() (BordePrices, error) {
	raw, err := s.useCase.GetSetting("borde_prices")
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return defaultBordePrices(), nil
		}
		return BordePrices{}, err
	}
	var prices BordePrices
	if err := json.Unmarshal([]byte(raw), &prices); err != nil {
		return defaultBordePrices(), nil
	}
	return prices, nil
}

func (s *Server) handleGetBordePrices(w http.ResponseWriter, r *http.Request, _ domain.User) {
	prices, err := s.getBordePrices()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, prices)
}

func (s *Server) handleSetBordePrices(w http.ResponseWriter, r *http.Request, admin domain.User) {
	var prices BordePrices
	if !decodeJSON(w, r, &prices) {
		return
	}
	for _, v := range []float64{prices.P, prices.S, prices.M, prices.L, prices.XL} {
		if v < 0 || math.IsNaN(v) || math.IsInf(v, 0) {
			http.Error(w, "los precios de borde deben ser números válidos y no negativos", http.StatusBadRequest)
			return
		}
	}
	raw, err := json.Marshal(prices)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := s.useCase.SetSetting("borde_prices", string(raw)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.audit(admin.ID, "settings.bordes", fmt.Sprintf("Se actualizaron los precios de borde: Personal %s, Pequeña %s, Mediana %s, Grande %s, XL %s",
		formatCOP(prices.P), formatCOP(prices.S), formatCOP(prices.M), formatCOP(prices.L), formatCOP(prices.XL)))
	writeJSON(w, http.StatusOK, prices)
}

// --- Red ---

func (s *Server) handleNetwork(w http.ResponseWriter, r *http.Request) {
	ip := localIP()
	writeJSON(w, http.StatusOK, map[string]string{
		"ip":  ip,
		"url": "http://" + ip + ":8080",
	})
}

func localIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "localhost"
	}

	var fallback string
	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok || ipNet.IP.IsLoopback() {
			continue
		}
		ip4 := ipNet.IP.To4()
		if ip4 == nil {
			continue
		}
		ip := ip4.String()
		if strings.HasPrefix(ip, "169.254.") {
			if fallback == "" {
				fallback = ip
			}
			continue
		}
		if strings.HasPrefix(ip, "192.168.") || strings.HasPrefix(ip, "10.") || strings.HasPrefix(ip, "172.") {
			return ip
		}
		if fallback == "" {
			fallback = ip
		}
	}
	if fallback != "" {
		return fallback
	}
	return "localhost"
}
