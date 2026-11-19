package routes

import (
	"net/http"

	"gotest/internal/handlers"
	"gotest/internal/httpapi"
	"gotest/internal/middleware"
)

func registerMerchantRoutes(api *http.ServeMux, h *handlers.MerchantHandler, bag *handlers.InventoryHandler, m *middleware.Middleware) {
	unavailable := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpapi.WriteError(w, 503, "not_ready", "Торговец и инвентарь временно недоступны", nil)
	})
	catalog, purchase, sell, inventory := unavailable, unavailable, unavailable, unavailable
	if h != nil {
		catalog, purchase = h.Catalog, h.Purchase
		sell = h.Sell
	}
	if bag != nil {
		inventory = bag.List
	}
	for _, endpoint := range []struct {
		path, method string
		handler      http.HandlerFunc
	}{
		{"/api/merchant", "GET", catalog}, {"/api/merchant/purchase", "POST", purchase}, {"/api/inventory", "GET", inventory},
		{"/api/merchant/sell", "POST", sell},
	} {
		api.Handle(endpoint.path, methodHandler(map[string]http.HandlerFunc{endpoint.method: m.Auth(endpoint.handler)}))
	}
}
