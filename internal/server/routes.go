package server

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func (s *Server) RegisterRoutes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"https://*", "http://*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/", s.HelloWorldHandler)

	r.Get("/health", s.healthHandler)
	r.Get("/api/*", s.anyHandler)

	return r
}

func (s *Server) anyHandler(w http.ResponseWriter, r *http.Request) {

	resp := make(map[string]string)
	path := r.URL.Path
	resp["message"] = "API endpoint reached"
	resp["path"] = path
	// generate tandom number between 0 and 2 for index
	ind := rand.Intn(2-0+1) + 0
	resp["db_index"] = fmt.Sprintf("%d", ind)
	fmt.Printf("Using Redis index %d for path %s\n", ind, path)
	res, err := s.db.QuotaIncr(int32(ind), r.Context(), path, 10, 30)
	if err != nil {
		log.Printf("error getting quota for path %s: %v", path, err)
		resp["quota_get_error"] = err.Error()
	} else {
		resp["quota_get_result"] = fmt.Sprintf("%v", res)
	}
	if res == -1 {
		resp["quota_status"] = "over limit"
	} else {
		s.db.IncrBy(int32(ind), r.Context(), fmt.Sprintf("total:%s", path), 1)
	}

	jsonResp, err := json.Marshal(resp)
	if err != nil {
		log.Fatalf("error handling JSON marshal. Err: %v", err)
	}

	_, _ = w.Write(jsonResp)
}

func (s *Server) HelloWorldHandler(w http.ResponseWriter, r *http.Request) {
	resp := make(map[string]string)
	resp["message"] = "Hello World"

	jsonResp, err := json.Marshal(resp)
	if err != nil {
		log.Fatalf("error handling JSON marshal. Err: %v", err)
	}

	_, _ = w.Write(jsonResp)
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	jsonResp, _ := json.Marshal(s.db.Health())
	_, _ = w.Write(jsonResp)
}
