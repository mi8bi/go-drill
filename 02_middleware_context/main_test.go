package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRequestIDMiddleware(t *testing.T) {
	tests := []struct {
		name            string
		incomingID      string
		wantHeaderExist bool
	}{
		{
			name:            "リクエストIDなし（自動生成されること）",
			incomingID:      "",
			wantHeaderExist: true,
		},
		{
			name:            "リクエストID指定あり（指定IDが引き継がれること）",
			incomingID:      "custom-trace-id-123",
			wantHeaderExist: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 1. テスト用のハンドラ（ContextからリクエストIDが取れるか検証）を作成
			handler := RequestIDMiddleware(requestIdHandler())

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.incomingID != "" {
				req.Header.Set("X-Request-ID", tt.incomingID)
			}
			rec := httptest.NewRecorder()

			// 2. ハンドラを実行
			handler.ServeHTTP(rec, req)

			// 3. レスポンスヘッダー X-Request-ID のチェック
			gotID := rec.Header().Get("X-Request-ID")
			if gotID == "" {
				t.Errorf("X-Request-ID header is empty")
			}
			if tt.incomingID != "" && gotID != tt.incomingID {
				t.Errorf("got X-Request-ID = %s, want %s", gotID, tt.incomingID)
			}
		})
	}
}
