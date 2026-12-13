package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"time"
)

// 1. データ構造
type LogEntry struct {
	Timestamp string
	Level     string
	Message   string
}

type AnalysisReport struct {
	TotalLogs         int
	LevelCounts       map[string]int
	ErrorKeywordCount int
}

// 2. Repository インターフェースと実装
type LogRepository interface {
	ParseStream(ctx context.Context, r io.Reader) ([]LogEntry, error)
}

type fileLogRepository struct{}

func NewFileLogRepository() LogRepository {
	return &fileLogRepository{}
}

func (r *fileLogRepository) ParseStream(ctx context.Context, rdr io.Reader) ([]LogEntry, error) {
	scanner := bufio.NewScanner(rdr)
	var entries []LogEntry

	for scanner.Scan() {
		// ★ contextのキャンセル/タイムアウトを毎行チェック！
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		// 簡易パース例: "2026-12-13T10:00:00Z [ERROR] Database connection failed"
		parts := strings.SplitN(line, " ", 3)
		if len(parts) < 3 {
			continue
		}

		level := strings.Trim(parts[1], "[]")
		entries = append(entries, LogEntry{
			Timestamp: parts[0],
			Level:     level,
			Message:   parts[2],
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

// 3. Service 構造体（Repository インターフェースに依存）
type LogAnalyzerService struct {
	repo LogRepository
}

func NewLogAnalyzerService(repo LogRepository) *LogAnalyzerService {
	return &LogAnalyzerService{repo: repo}
}

func (s *LogAnalyzerService) Analyze(ctx context.Context, r io.Reader, targetKeyword string) (*AnalysisReport, error) {
	entries, err := s.repo.ParseStream(ctx, r)
	if err != nil {
		return nil, fmt.Errorf("failed to parse logs: %w", err)
	}

	report := &AnalysisReport{
		LevelCounts: make(map[string]int),
	}

	for _, entry := range entries {
		report.TotalLogs++
		report.LevelCounts[entry.Level]++
		if strings.Contains(strings.ToLower(entry.Message), strings.ToLower(targetKeyword)) {
			report.ErrorKeywordCount++
		}
	}

	return report, nil
}

func main() {
	file := flag.String("f", "access.log", "chose your analyze file")
	t := flag.Int("t", 5000, "time out timer (millisec)")
	keyword := flag.String("k", "INFO", "keyword")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(*t)*time.Millisecond)
	defer cancel()

	f, err := os.Open(*file)
	if err != nil {
		log.Fatalf("can not file open : %v", err)
		return
	}

	service := NewLogAnalyzerService(NewFileLogRepository())
	report, err := service.Analyze(ctx, f, *keyword)
	if err != nil {
		log.Fatalf("analyze fatal error : %v", err)
		return
	}

	log.Println(report)
}
