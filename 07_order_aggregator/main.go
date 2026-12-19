package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/mi8bi/go-drill/07_order_aggregator/logger"
)

type Order struct {
	OrderID    string
	CustomerID string
	Category   string
	Amount     int
	Status     string
}

type Aggregator struct {
	TotalLines      int
	ValidOrders     int
	CancelledOrders int
	InvalidOrders   int
	CategorySales   map[string]int
	CategoryItems   map[string]int
	CustomerSales   map[string]int
}

func NewAggregator() *Aggregator {
	return &Aggregator{
		CategorySales: make(map[string]int),
		CategoryItems: make(map[string]int),
		CustomerSales: make(map[string]int),
	}
}

func (a *Aggregator) ProcessStream(r io.Reader) {
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.Split(line, ",")
		if len(parts) < 5 {
			a.TotalLines++
			a.InvalidOrders++
			logger.Warn("invalid format: insufficient fields")
			continue
		}

		// ★ ヘッダー行をスキップ
		if parts[0] == "order_id" {
			continue
		}

		a.TotalLines++

		amount, err := strconv.Atoi(parts[3])
		if err != nil {
			a.InvalidOrders++
			logger.Warn(fmt.Sprintf("invalid amount: %v", err))
			continue
		}

		status := parts[4]
		if status == "CANCELLED" {
			a.CancelledOrders++
			continue
		}

		if status != "COMPLETED" {
			a.InvalidOrders++
			logger.Warn(fmt.Sprintf("invalid status: %s", status))
			continue
		}

		// 有効な注文の集計
		a.ValidOrders++
		category := parts[2]
		customerID := parts[1]

		a.CategorySales[category] += amount
		a.CategoryItems[category]++
		a.CustomerSales[customerID] += amount
	}

	if scanner.Err() != nil {
		logger.Error(fmt.Sprintf("error reading input: %v", scanner.Err()))
	}
}

func (a *Aggregator) PrintSummary() {
	fmt.Println("--- Summary Report ---")
	fmt.Printf("Total Lines: %d\n", a.TotalLines)
	fmt.Printf("Valid Orders: %d\n", a.ValidOrders)
	fmt.Printf("Cancelled Orders: %d\n", a.CancelledOrders)
	fmt.Printf("Invalid Orders: %d\n\n", a.InvalidOrders)
}

func (a *Aggregator) PrintCategorySales() {
	fmt.Println("--- Sales by Category ---")
	// 出力順序を一定にしたい場合はスライスのソートを検討
	for category, sales := range a.CategorySales {
		items := a.CategoryItems[category]
		fmt.Printf("%s: %d (%d items)\n", category, sales, items)
	}
	fmt.Println()
}

func (a *Aggregator) PrintTopCustomer() {
	fmt.Println("--- Top Customer ---")
	var topCustomer string
	var maxSales int

	for customer, sales := range a.CustomerSales {
		if sales > maxSales {
			maxSales = sales
			topCustomer = customer
		}
	}
	fmt.Printf("%s: %d\n", topCustomer, maxSales)
}

func main() {
	file := flag.String("f", "orders.csv", "path to orders csv file")
	flag.Parse()

	f, err := os.Open(*file)
	if err != nil {
		log.Fatalf("failed to open file: %v", err)
	}
	defer f.Close()

	agg := NewAggregator()
	// ★ 1回だけスキャンを実行してデータを集計する
	agg.ProcessStream(f)

	// 結果の表示
	agg.PrintSummary()
	agg.PrintCategorySales()
	agg.PrintTopCustomer()
}
