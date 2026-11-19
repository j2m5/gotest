package routes

import (
	"gotest/internal/handlers"
	"gotest/internal/httpapi"
	"gotest/internal/middleware"
	"net/http"
)

func registerEquipmentRoutes(api *http.ServeMux, h *handlers.EquipmentHandler, m *middleware.Middleware) {
	unavailable := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpapi.WriteError(w, 503, "not_ready", "Экипировка временно недоступна", nil)
	})
	read, change := unavailable, unavailable
	if h != nil {
		read, change = h.View, h.Change
	}
	api.Handle("/api/equipment", methodHandler(map[string]http.HandlerFunc{"GET": m.Auth(read), "PUT": m.Auth(change)}))
}
