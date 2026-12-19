package main

import (
	"bufio"
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/mi8bi/go-drill/07_order_aggregator/logger"
)

type Summary struct {
	Total    int
	Valid    int
	Canceled int
	Invalid  int
}

func (s *Summary) String() string {
	var sb strings.Builder

	sb.WriteString("--- Summary Report ---\n")
	sb.WriteString(fmt.Sprintf("Total Lines: %d\n", s.Total))
	sb.WriteString(fmt.Sprintf("Valid Orders: %d\n", s.Valid))
	sb.WriteString(fmt.Sprintf("Cancelled Orders: %d\n", s.Canceled))
	sb.WriteString(fmt.Sprintf("Invalid Orders: %d\n", s.Invalid))

	return sb.String()
}

type Category string

type Sales struct {
	Count map[Category]int
	Sum   map[Category]int
}

func (s *Sales) String() string {
	var sb strings.Builder

	sb.WriteString("--- Sales by Category ---\n")
	for k := range s.Count {
		sb.WriteString(fmt.Sprintf("%s: %d (%d items)\n", k, s.Sum[k], s.Count[k]))
	}
	return sb.String()
}

type Status int

const (
	COMPLETED Status = iota
	CANCELLED
)

func (s Status) String() string {
	switch s {
	case COMPLETED:
		return "COMPLETED"
	case CANCELLED:
		return "CANCELLED"
	default:
		return "unknown"
	}
}

// ParseStatus はバイト列からStatusを判定します（アロケーション削減のため[]byteで比較）
func ParseStatus(b []byte) (Status, error) {
	switch {
	case bytes.Equal(b, []byte("COMPLETED")):
		return COMPLETED, nil
	case bytes.Equal(b, []byte("CANCELLED")):
		return CANCELLED, nil
	default:
		return -1, fmt.Errorf("unknown status: %s", b)
	}
}

type Customer struct {
	Name string
	Sum  int
}

func (c *Customer) String() string {
	return fmt.Sprintf("%s : %d", c.Name, c.Sum)
}

type CsvEntry struct {
	Name     string
	Category Category
	Amount   int
	Status   Status
}

type CsvRepository struct{}

func NewCsvRepository() *CsvRepository {
	return &CsvRepository{}
}

func (r *CsvRepository) ParseStream(ctx context.Context, rdr io.Reader) ([]CsvEntry, error) {
	scanner := bufio.NewScanner(rdr)
	var entries []CsvEntry
	var comma = []byte(",")

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		bytesLine := scanner.Bytes()
		if len(bytes.TrimSpace(bytesLine)) == 0 {
			continue
		}

		parts := bytes.Split(bytesLine, comma)
		if len(parts) < 5 {
			continue
		}

		// 各カラムのトリム
		nameBytes := bytes.TrimSpace(parts[1])
		categoryBytes := bytes.TrimSpace(parts[2])
		amountBytes := bytes.TrimSpace(parts[3])
		statusBytes := bytes.TrimSpace(parts[4])

		// 金額のパース（[]byteをstringに変換せずパース）
		amount, err := strconv.Atoi(string(amountBytes))
		if err != nil {
			logger.Warn(fmt.Sprintf("invalid amount: %v", err))
			amount = -1
		}

		// ステータスのパース
		status, err := ParseStatus(statusBytes)
		if err != nil {
			logger.Warn(fmt.Sprintf("invalid status: %v", err))
			continue
		}

		entries = append(entries, CsvEntry{
			Name:     string(nameBytes),
			Category: Category(categoryBytes),
			Amount:   amount,
			Status:   status,
		})
	}

	// スキャン中のI/Oエラーを確認
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan error: %w", err)
	}

	return entries, nil
}

type CsvAnalyzerService struct {
	repo *CsvRepository
}

func NewCsvAnalyzerService(repo *CsvRepository) *CsvAnalyzerService {
	return &CsvAnalyzerService{repo: repo}
}

func (s *CsvAnalyzerService) GetSummary(ctx context.Context, r io.Reader) (*Summary, error) {
	entries, err := s.repo.ParseStream(ctx, r)
	if err != nil {
		return nil, fmt.Errorf("failed to get summary: %w", err)
	}

	summary := &Summary{}
	for _, entry := range entries {
		summary.Total++
		if entry.Amount == -1 && entry.Status == COMPLETED {
			summary.Invalid++
		} else if entry.Status == COMPLETED {
			summary.Valid++
		} else if entry.Status == CANCELLED {
			summary.Canceled++
		}
	}

	return summary, nil
}

func (s *CsvAnalyzerService) GetSales(ctx context.Context, r io.Reader) (*Sales, error) {
	entries, err := s.repo.ParseStream(ctx, r)
	if err != nil {
		return nil, fmt.Errorf("failed to get sales: %w", err)
	}

	sales := &Sales{
		Count: make(map[Category]int),
		Sum:   make(map[Category]int),
	}

	for _, entry := range entries {
		if entry.Amount == -1 && entry.Status == COMPLETED {
			continue
		}
		if entry.Status == COMPLETED {
			sales.Count[entry.Category]++
			sales.Sum[entry.Category] += entry.Amount
		}
	}

	return sales, nil
}

func (s *CsvAnalyzerService) GetTopCustomer(ctx context.Context, r io.Reader) (*Customer, error) {
	entries, err := s.repo.ParseStream(ctx, r)
	if err != nil {
		return nil, fmt.Errorf("failed to get sales: %w", err)
	}

	var customers = make(map[string]*Customer)
	for _, entry := range entries {
		if entry.Amount == -1 && entry.Status == COMPLETED {
			continue
		}
		if entry.Status == COMPLETED {
			if _, exists := customers[entry.Name]; !exists {
				customers[entry.Name] = &Customer{
					Name: entry.Name,
					Sum:  0,
				}
			}
			customers[entry.Name].Sum += entry.Amount
		}
	}

	var topCustomer *Customer
	for _, customer := range customers {
		if topCustomer == nil || customer.Sum > topCustomer.Sum {
			topCustomer = customer
		}
	}
	return topCustomer, nil
}

type Args struct {
	file *string
}

func parseArgs() Args {
	var args Args
	file := flag.String("f", "orders.csv", "chose your analyze file")
	flag.Parse()

	args.file = file
	return args
}

func main() {
	logger.SetLevel(logger.LevelInfo) // ログレベルを設定（必要に応じて変更可能）
	args := parseArgs()
	f, err := os.Open(*args.file)
	if err != nil {
		logger.Error(fmt.Sprintf("can not file open : %v", err))
	}
	defer f.Close()

	service := NewCsvAnalyzerService(NewCsvRepository())
	ctx := context.Background()

	summary, err := service.GetSummary(ctx, f)
	if err != nil {
		logger.Error(fmt.Sprintf("failed to get summary: %v", err))
	}
	fmt.Println(summary)

	// ファイルを再度開く必要がある（ScannerはEOFに達しているため）
	f.Seek(0, io.SeekStart)
	sales, err := service.GetSales(ctx, f)
	if err != nil {
		logger.Error(fmt.Sprintf("failed to get sales: %v", err))
	}
	fmt.Println(sales)

	f.Seek(0, io.SeekStart)
	topCustomer, err := service.GetTopCustomer(ctx, f)
	if err != nil {
		logger.Error(fmt.Sprintf("failed to get top customer: %v", err))
	}
	fmt.Println("--- Top Customer ---")
	fmt.Println(topCustomer)
}
