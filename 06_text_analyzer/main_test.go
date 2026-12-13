package main

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

// ★ モックリポジトリ（Service層のテスト用）
type mockLogRepository struct {
	entries []LogEntry
	err     error
}

func (m *mockLogRepository) ParseStream(ctx context.Context, r io.Reader) ([]LogEntry, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.entries, nil
}

func TestLogAnalyzerService_Analyze(t *testing.T) {
	ctx := context.Background()

	t.Run("Service層の単体テスト（モックリポジトリ使用）", func(t *testing.T) {
		// モックデータ準備
		mockRepo := &mockLogRepository{
			entries: []LogEntry{
				{Timestamp: "2026-12-13T10:00:00Z", Level: "INFO", Message: "System started"},
				{Timestamp: "2026-12-13T10:00:01Z", Level: "ERROR", Message: "Database connection failed"},
				{Timestamp: "2026-12-13T10:00:02Z", Level: "ERROR", Message: "Payment process failed"},
			},
		}

		// インターフェース経由でモックを注入
		service := NewLogAnalyzerService(mockRepo)

		// 実行（ダミーのReaderを渡す）
		report, err := service.Analyze(ctx, strings.NewReader(""), "failed")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// 集計結果の判定
		if report.TotalLogs != 3 {
			t.Errorf("TotalLogs = %d, want 3", report.TotalLogs)
		}
		if report.LevelCounts["ERROR"] != 2 {
			t.Errorf("LevelCounts['ERROR'] = %d, want 2", report.LevelCounts["ERROR"])
		}
		if report.ErrorKeywordCount != 2 {
			t.Errorf("ErrorKeywordCount = %d, want 2", report.ErrorKeywordCount)
		}
	})
}

func TestFileLogRepository_ParseStream(t *testing.T) {
	repo := NewFileLogRepository()

	t.Run("正常系: ログ行のパース検証", func(t *testing.T) {
		ctx := context.Background()
		logData := "2026-12-13T10:00:00Z [INFO] System started\n2026-12-13T10:00:01Z [ERROR] Connection failed"

		entries, err := repo.ParseStream(ctx, strings.NewReader(logData))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(entries) != 2 {
			t.Fatalf("len(entries) = %d, want 2", len(entries))
		}
		if entries[1].Level != "ERROR" || entries[1].Message != "Connection failed" {
			t.Errorf("got entry[1] = %+v", entries[1])
		}
	})

	t.Run("異常系: context キャンセル・タイムアウト検知の検証", func(t *testing.T) {
		// 事前にキャンセル済みの context を作成
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // 即時キャンセル

		logData := "2026-12-13T10:00:00Z [INFO] System started"
		_, err := repo.ParseStream(ctx, strings.NewReader(logData))

		// 即座に context.Canceled エラーが返ってくるか検証
		if !errors.Is(err, context.Canceled) {
			t.Errorf("expected context.Canceled, got %v", err)
		}
	})
}
