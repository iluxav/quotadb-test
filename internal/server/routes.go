package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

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
	r.Get("/api/{key}/{limit}/{seconds}", s.anyHandler)

	return r
}

func (s *Server) anyHandler(w http.ResponseWriter, r *http.Request) {

	resp := make(map[string]string)
	path := r.URL.Path
	key := chi.URLParam(r, "key")
	limitStr := chi.URLParam(r, "limit")
	secondsStr := chi.URLParam(r, "seconds")
	resp["message"] = "API endpoint reached"
	resp["path"] = path
	resp["key"] = key
	resp["limit"] = limitStr
	resp["seconds"] = secondsStr

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		log.Printf("error parsing limit: %v", err)
		resp["parse_error"] = "invalid limit"
		jsonResp, _ := json.Marshal(resp)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write(jsonResp)
		return
	}

	seconds, err := strconv.Atoi(secondsStr)
	if err != nil {
		log.Printf("error parsing seconds: %v", err)
		resp["parse_error"] = "invalid seconds"
		jsonResp, _ := json.Marshal(resp)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write(jsonResp)
		return
	}

	res, err := s.db.QuotaIncr(r.Context(), key, limit, seconds)
	if err != nil {
		log.Printf("error getting quota for path %s: %v", key, err)
		resp["quota_get_error"] = err.Error()
	} else {
		resp["quota_get_result"] = fmt.Sprintf("%v", res)
	}
	if res == -1 {
		resp["quota_status"] = "over limit"
		total, _ := s.db.Get(r.Context(), fmt.Sprintf("total:%s", key))
		resp["total"] = total

	} else {
		total, _ := s.db.IncrBy(r.Context(), fmt.Sprintf("total:%s", key), 1)
		resp["total"] = fmt.Sprintf("%v", total)
	}

	re, _ := s.db.QuotaGet(r.Context(), key)
	remaining := re[2]
	resp["remaining"] = fmt.Sprintf("%v", remaining)
	fmt.Printf("%v", re)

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
