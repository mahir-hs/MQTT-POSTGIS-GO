package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/yourusername/gps-tracker/internal/models"
	"github.com/yourusername/gps-tracker/internal/service"
)

type Handler struct {
	locationService service.LocationService
}

func NewHandler(locationService service.LocationService) *Handler {
	return &Handler{
		locationService: locationService,
	}
}

func (h *Handler) Router() chi.Router {
	r := chi.NewRouter()

	// Health check
	r.Get("/health", h.Health)

	// Device location endpoints
	r.Post("/api/v1/locations", h.CreateLocation)
	r.Get("/api/v1/devices/{deviceID}/location/latest", h.GetLatestLocation)
	r.Get("/api/v1/devices/{deviceID}/locations", h.GetLocationHistory)
	r.Get("/api/v1/locations/live", h.GetAllLiveLocations)

	return r
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (h *Handler) CreateLocation(w http.ResponseWriter, r *http.Request) {
	var req models.LocationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid request"})
		return
	}

	// TODO: Extract IMEI from request header or body
	imei := r.Header.Get("X-Device-IMEI")
	if imei == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "missing IMEI"})
		return
	}

	if err := h.locationService.ProcessLocationUpdate(r.Context(), imei, &req); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "created"})
}

func (h *Handler) GetLatestLocation(w http.ResponseWriter, r *http.Request) {
	deviceID := chi.URLParam(r, "deviceID")

	location, err := h.locationService.GetLatestLocation(r.Context(), deviceID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	if location == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(location)
}

func (h *Handler) GetLocationHistory(w http.ResponseWriter, r *http.Request) {
	deviceID := chi.URLParam(r, "deviceID")
	limit := 100 // Default limit

	locations, err := h.locationService.GetLocationHistory(r.Context(), deviceID, limit)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(locations)
}

func (h *Handler) GetAllLiveLocations(w http.ResponseWriter, r *http.Request) {
	locations, err := h.locationService.GetAllLiveLocations(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(locations)
}
