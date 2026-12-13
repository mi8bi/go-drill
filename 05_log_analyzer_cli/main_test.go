package main

import (
	"strings"
	"testing"
)

func TestParseLogLine(t *testing.T) {
	tests := []struct {
		name         string
		line         string
		wantCode     int
		wantDuration int64
		wantErr      bool
	}{
		{
			name:         "正常なログ行",
			line:         "2026-12-12T10:00:00Z\tGET\t/api/v1/users\t200\t45",
			wantCode:     200,
			wantDuration: 45,
			wantErr:      false,
		},
		{
			name:    "フィールド不足",
			line:    "2026-12-12T10:00:00Z\tGET\t/api/v1/users",
			wantErr: true,
		},
		{
			name:    "ステータスコードが数値ではない",
			line:    "2026-12-12T10:00:00Z\tGET\t/api/v1/users\tINVALID\t45",
			wantErr: true,
		},
		{
			name:    "応答時間が数値ではない",
			line:    "2026-12-12T10:00:00Z\tGET\t/api/v1/users\t200\tINVALID",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotCode, gotDuration, err := parseLogLine(tt.line)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseLogLine() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr {
				if gotCode != tt.wantCode {
					t.Errorf("gotCode = %d, want %d", gotCode, tt.wantCode)
				}
				if gotDuration != tt.wantDuration {
					t.Errorf("gotDuration = %d, want %d", gotDuration, tt.wantDuration)
				}
			}
		})
	}
}

func TestAnalyzeLog(t *testing.T) {
	t.Run("正常データと不正データ混在時の集計", func(t *testing.T) {
		logData := `2026-12-12T10:00:00Z	GET	/index.html	200	15
2026-12-12T10:00:01Z	POST	/api/login	200	120
invalid log line format
2026-12-12T10:00:02Z	GET	/images/logo.png	304	5

2026-12-12T10:00:03Z	GET	/unknown	404	10
2026-12-12T10:00:04Z	POST	/api/pay	500	450`

		reader := strings.NewReader(logData)
		summary, err := analyzeLog(reader)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// 不正行・空行を除いた5件が処理されているか
		if summary.TotalRequests != 5 {
			t.Errorf("TotalRequests = %d, want 5", summary.TotalRequests)
		}

		// 合計時間の検証 (15 + 120 + 5 + 10 + 450 = 600)
		if summary.TotalDuration != 600 {
			t.Errorf("TotalDuration = %d, want 600", summary.TotalDuration)
		}

		// ステータスコードごとの件数検証
		wantStatus := map[int]int{
			200: 2,
			304: 1,
			404: 1,
			500: 1,
		}

		for code, wantCount := range wantStatus {
			if gotCount := summary.StatusCounts[code]; gotCount != wantCount {
				t.Errorf("StatusCounts[%d] = %d, want %d", code, gotCount, wantCount)
			}
		}
	})

	t.Run("空入力の処理", func(t *testing.T) {
		reader := strings.NewReader("")
		summary, err := analyzeLog(reader)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if summary.TotalRequests != 0 {
			t.Errorf("TotalRequests = %d, want 0", summary.TotalRequests)
		}
	})
}
