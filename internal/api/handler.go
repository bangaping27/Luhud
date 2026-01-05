package api

import (
	"encoding/json"
	"html/template"
	"net/http"

	"github.com/apingbos/luhud/internal/store"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Server struct {
	store     store.Store
	templates *template.Template
}

func NewServer(s store.Store) *Server {
	// Parse all templates - they need to be associated properly
	tmpl := template.Must(template.ParseFiles(
		"web/templates/layout.html",
		"web/templates/dashboard.html",
		"web/templates/service_cards.html",
	))
	return &Server{
		store:     s,
		templates: tmpl,
	}
}

func (s *Server) Routes() chi.Router {
	r := chi.NewRouter()

	// UI Routes
	r.Get("/", s.renderDashboard)
	r.Get("/api/v1/ui/services", s.renderServiceCards)

	// API Routes
	r.Get("/services", s.listServices)
	r.Post("/services", s.createService)
	r.Get("/services/{id}", s.getService)
	r.Delete("/services/{id}", s.deleteService)
	r.Get("/services/{id}/history", s.getServiceHistory)

	return r
}

func (s *Server) renderDashboard(w http.ResponseWriter, r *http.Request) {
	// Get services data for dashboard
	services, err := s.store.ListServices(r.Context())
	if err != nil {
		// Log error but show empty dashboard instead of failing
		http.Error(w, "Unable to load services", http.StatusInternalServerError)
		return
	}
	
	data := map[string]interface{}{
		"Services": services,
	}
	
	s.templates.ExecuteTemplate(w, "layout.html", data)
}

func (s *Server) renderServiceCards(w http.ResponseWriter, r *http.Request) {
	services, err := s.store.ListServices(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.templates.ExecuteTemplate(w, "service_cards.html", services)
}

func (s *Server) listServices(w http.ResponseWriter, r *http.Request) {
	services, err := s.store.ListServices(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, services)
}

func (s *Server) createService(w http.ResponseWriter, r *http.Request) {
	var svc store.Service
	if err := json.NewDecoder(r.Body).Decode(&svc); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := s.store.CreateService(r.Context(), &svc); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusCreated, svc)
}

func (s *Server) getService(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	svc, err := s.store.GetService(r.Context(), id)
	if err != nil {
		http.Error(w, "service not found", http.StatusNotFound)
		return
	}
	respondJSON(w, http.StatusOK, svc)
}

func (s *Server) deleteService(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if err := s.store.DeleteService(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) getServiceHistory(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	results, err := s.store.GetLatestResults(r.Context(), id, 50)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	respondJSON(w, http.StatusOK, results)
}

func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
