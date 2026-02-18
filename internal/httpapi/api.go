package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/simek-m/customers/internal/customers"
	"github.com/simek-m/customers/internal/types"
)

// API is an HTTP API for the customers service.
type API struct {
	port             string
	customersService *customers.Service
}

// New creates a new API.
func New(port string, customersService *customers.Service) *API {
	return &API{
		port:             port,
		customersService: customersService,
	}
}

// ServeHTTP starts the HTTP API server and blocks
// until `ctx` is canceled.
func (api *API) ServeHTTP(ctx context.Context) error {
	mux := http.NewServeMux()
	api.RegisterRoutes(mux)

	server := &http.Server{
		Addr:              ":" + api.port,
		Handler:           mux,
		ReadHeaderTimeout: 60 * time.Second,
	}

	slog.Info("starting server", "port", api.port)

	// Wait for context cancellation and shutdown the server.
	go func() {
		<-ctx.Done()
		slog.Info("stopping server")
		if err := server.Shutdown(ctx); err != nil {
			slog.Error("server shutdown error", "error", err)
		}
	}()

	err := server.ListenAndServe()
	if !errors.Is(err, http.ErrServerClosed) {
		return err
	}

	<-ctx.Done()
	slog.Info("server stopped")

	return nil
}

type SaveRequest struct {
	ExternalID  string    `json:"external_id"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	DateOfBirth time.Time `json:"date_of_birth"`
}

type CustomerResponse struct {
	ExternalID  string    `json:"external_id"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	DateOfBirth time.Time `json:"date_of_birth"`
}

// RegisterRoutes registers the HTTP routes.
func (api *API) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /save/", api.SaveHandler)
	mux.HandleFunc("GET /{id}", api.GetHandler)
}

func (api *API) SaveHandler(w http.ResponseWriter, r *http.Request) {
	req := SaveRequest{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		slog.Warn("invalid request body", "error", err)
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	// Validate required fields (all mandatory).
	if req.ExternalID == "" || req.Name == "" || req.Email == "" || req.DateOfBirth.IsZero() {
		slog.Warn("missing required fields", "external_id", req.ExternalID)
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	// Try to parse the UUID.
	customerID, err := uuid.Parse(req.ExternalID)
	if err != nil {
		slog.Warn("invalid external ID", "external_id", req.ExternalID, "error", err)
		http.Error(w, fmt.Sprintf("Invalid external ID: %v", err), http.StatusBadRequest)
		return
	}
	customer := &types.Customer{
		ExternalID:  customerID,
		Name:        req.Name,
		Email:       req.Email,
		DateOfBirth: req.DateOfBirth,
	}

	// Save the customer or update if exists.
	saved, err := api.customersService.Save(r.Context(), customer)
	if err != nil {
		slog.Error("failed to save customer", "external_id", req.ExternalID, "error", err)
		http.Error(w, fmt.Sprintf("Error saving customer: %v", err), http.StatusInternalServerError)
		return
	}

	slog.Info("customer saved", "external_id", saved.ExternalID.String())

	// Return the saved data.
	customerResp := CustomerResponse{
		ExternalID:  saved.ExternalID.String(),
		Name:        saved.Name,
		Email:       saved.Email,
		DateOfBirth: saved.DateOfBirth,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err = json.NewEncoder(w).Encode(customerResp); err != nil {
		slog.Error("failed to write response", "error", err)
	}
}

func (api *API) GetHandler(w http.ResponseWriter, r *http.Request) {
	// Extract ID from the URL.
	id := r.PathValue("id")
	if id == "" {
		slog.Warn("missing id in request")
		http.Error(w, "ID is required", http.StatusBadRequest)
		return
	}

	// Try to parse the UUID.
	idParsed, err := uuid.Parse(id)
	if err != nil {
		slog.Warn("invalid UUID", "id", id, "error", err)
		http.Error(w, fmt.Sprintf("Invalid UUID: %v", err), http.StatusBadRequest)
		return
	}

	// Read the customer if exists.
	customer, err := api.customersService.Get(r.Context(), idParsed)
	if err != nil {
		slog.Error("failed to get customer by ID", "id", id, "error", err)
		http.Error(w, "Customer not found", http.StatusNotFound)
		return
	}

	slog.Info("customer retrieved", "external_id", id)

	resp := CustomerResponse{
		ExternalID:  customer.ExternalID.String(),
		Name:        customer.Name,
		Email:       customer.Email,
		DateOfBirth: customer.DateOfBirth,
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(resp)
	if err != nil {
		slog.Error("failed to write response", "error", err)
		return
	}
}
