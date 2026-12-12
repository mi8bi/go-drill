package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type Article struct {
	ID    int64
	Title string
	Body  string
}

func (a Article) print() {
	fmt.Printf("id: %d, Title: %s, Body: %s\n", a.ID, a.Title, a.Body)
}

type PatchArticleRequest struct {
	Title *string `json:"title"`
	Body  *string `json:"body"`
}

func writeJson(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		fmt.Printf("failed to encode json: %v\n", err)
	}
}

func applyPatch(article *Article, req PatchArticleRequest) {
	if req.Title != nil {
		article.Title = *req.Title
	}
	if req.Body != nil {
		article.Body = *req.Body
	}
}

func handlePatchArticle(article *Article) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req PatchArticleRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			if errors.Is(err, io.EOF) {
				writeJson(w, http.StatusBadRequest, map[string]string{"error": "request body is required"})
				return
			}
			writeJson(w, http.StatusBadRequest, map[string]string{"error": "invalid json format"})
			return
		}

		applyPatch(article, req)
		article.print()
		writeJson(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func main() {
	var article Article

	mux := http.NewServeMux()
	mux.HandleFunc("PATCH /", handlePatchArticle(&article))

	addr := ":8080"
	fmt.Printf("server listening on %s\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		fmt.Println(err)
	}
}
