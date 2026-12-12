package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlePatchArticle(t *testing.T) {
	tests := []struct {
		name           string
		reqBody        string
		initialArticle Article
		wantCode       int
		wantArticle    Article
	}{
		{
			name:           "両方更新",
			reqBody:        `{"title": "新タイトル", "body": "新本文"}`,
			initialArticle: Article{ID: 1, Title: "旧タイトル", Body: "旧本文"},
			wantCode:       http.StatusOK,
			wantArticle:    Article{ID: 1, Title: "新タイトル", Body: "新本文"},
		},
		{
			name:           "bodyを明示的に空文字に更新",
			reqBody:        `{"body": ""}`,
			initialArticle: Article{ID: 1, Title: "旧タイトル", Body: "旧本文"},
			wantCode:       http.StatusOK,
			wantArticle:    Article{ID: 1, Title: "旧タイトル", Body: ""},
		},
		{
			name:           "bodyフィールド省略（未指定のため保持）",
			reqBody:        `{"title": "更新タイトルのみ"}`,
			initialArticle: Article{ID: 1, Title: "旧タイトル", Body: "旧本文"},
			wantCode:       http.StatusOK,
			wantArticle:    Article{ID: 1, Title: "更新タイトルのみ", Body: "旧本文"},
		},
		{
			name:           "空リクエストボディ（400 Bad Request）",
			reqBody:        "",
			initialArticle: Article{ID: 1, Title: "旧タイトル", Body: "旧本文"},
			wantCode:       http.StatusBadRequest,
			wantArticle:    Article{ID: 1, Title: "旧タイトル", Body: "旧本文"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			targetArticle := tt.initialArticle
			handler := handlePatchArticle(&targetArticle)

			req := httptest.NewRequest(http.MethodPatch, "/", strings.NewReader(tt.reqBody))
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tt.wantCode {
				t.Errorf("status code = %d, want %d", rec.Code, tt.wantCode)
			}

			if targetArticle != tt.wantArticle {
				t.Errorf("got article = %+v, want %+v", targetArticle, tt.wantArticle)
			}
		})
	}
}
