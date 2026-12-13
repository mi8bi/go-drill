package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"uuid"
)

type contextKey string

const reqIdKey contextKey = "contextKey"

func writeJson(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("failed to encode json: %v", err)
	}
}

func RequestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = uuid.New().String()
		}

		// レスポンスヘッダーにもリクエストIDを設定
		w.Header().Set("X-Request-ID", requestID)

		ctx := context.WithValue(r.Context(), reqIdKey, requestID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func requestIdHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		requestID, ok := r.Context().Value(reqIdKey).(string)
		if !ok {
			writeJson(w, http.StatusBadRequest, map[string]string{"status": "bad request"})
			return
		}
		log.Printf("request id: %v", requestID)
		writeJson(w, http.StatusOK, map[string]string{"requestID": requestID})
	}
}

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", requestIdHandler())
	middledMux := RequestIDMiddleware(mux)

	addr := ":8080"
	log.Println("server listening on", addr)
	if err := http.ListenAndServe(addr, middledMux); err != nil {
		log.Fatalln(err)
	}
}
