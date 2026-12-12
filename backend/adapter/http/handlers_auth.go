package httpadapter

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/JoseMRG19/Magarita-s-Pizzas/backend/domain"
)

func roleLabel(role string) string {
	switch role {
	case "admin":
		return "administrador"
	case "mesero":
		return "mesero"
	default:
		if role == "" {
			return "usuario"
		}
		return role
	}
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	user, err := s.useCase.Authenticate(strings.TrimSpace(body.Username), body.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	token, err := s.createSession(user)
	if err != nil {
		http.Error(w, "no se pudo crear la sesión", http.StatusInternalServerError)
		return
	}
	user.Token = token
	s.audit(user.ID, "auth.login", fmt.Sprintf("El usuario %s (%s) ingresó al sistema", user.Username, roleLabel(user.Role)))
	writeJSON(w, http.StatusOK, user)
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	s.destroySession(r)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	hasUsers, err := s.useCase.HasUsers()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"has_users": hasUsers})
}

func (s *Server) handleAuthSetup(w http.ResponseWriter, r *http.Request) {
	hasUsers, err := s.useCase.HasUsers()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if hasUsers {
		http.Error(w, "ya existe un usuario administrador", http.StatusConflict)
		return
	}
	var body struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	username := strings.TrimSpace(body.Username)
	if username == "" || len(body.Password) < 4 {
		http.Error(w, "usuario requerido y contraseña de al menos 4 caracteres", http.StatusBadRequest)
		return
	}
	user, err := s.useCase.CreateUser(username, body.Password, "admin")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	token, err := s.createSession(user)
	if err != nil {
		http.Error(w, "no se pudo crear la sesión", http.StatusInternalServerError)
		return
	}
	user.Token = token
	s.audit(user.ID, "auth.setup", fmt.Sprintf("Se creó el administrador inicial: %s", user.Username))
	writeJSON(w, http.StatusCreated, user)
}

func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request, admin domain.User) {
	var body struct {
		AdminPassword string `json:"admin_password"`
		Username      string `json:"username"`
		Password      string `json:"password"`
		Role          string `json:"role"`
	}
	if !decodeJSON(w, r, &body) {
		return
	}
	// Defensa adicional: si envían la contraseña del admin, debe ser correcta.
	if strings.TrimSpace(body.AdminPassword) != "" {
		if _, err := s.useCase.Authenticate(admin.Username, body.AdminPassword); err != nil {
			http.Error(w, "contraseña de administrador incorrecta", http.StatusForbidden)
			return
		}
	}
	role := strings.TrimSpace(body.Role)
	if role == "" || role == "waiter" {
		role = "mesero"
	}
	if role != "mesero" && role != "admin" {
		http.Error(w, "rol inválido", http.StatusBadRequest)
		return
	}
	username := strings.TrimSpace(body.Username)
	if username == "" || len(body.Password) < 4 {
		http.Error(w, "usuario requerido y contraseña de al menos 4 caracteres", http.StatusBadRequest)
		return
	}
	user, err := s.useCase.CreateUser(username, body.Password, role)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			http.Error(w, "el usuario ya existe", http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.audit(admin.ID, "user.create", fmt.Sprintf("Se creó el usuario %s con rol %s", user.Username, roleLabel(user.Role)))
	writeJSON(w, http.StatusCreated, user)
}

// --- Productos ---
