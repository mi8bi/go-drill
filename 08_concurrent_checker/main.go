package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/mi8bi/go-drill/08_concurrent_checker/args"
	"github.com/mi8bi/go-drill/08_concurrent_checker/logger"
	"github.com/mi8bi/go-drill/08_concurrent_checker/net"
)

type Aggregator struct {
	TotalUrls   int
	SuccessUrls int
	FailedUrls  int
}

func (a *Aggregator) String() string {
	var sb strings.Builder
	sb.WriteString("--- Health Check Summary ---\n")
	sb.WriteString(fmt.Sprintf("Total URLs Checked: %d\n", a.TotalUrls))
	sb.WriteString(fmt.Sprintf("Successful (OK): %d\n", a.SuccessUrls))
	sb.WriteString(fmt.Sprintf("Failed (NG): %d\n", a.FailedUrls))
	return sb.String()
}

func NewAggregator() *Aggregator {
	return &Aggregator{}
}

func (a *Aggregator) ProcessStream(ctx context.Context, r io.Reader) ([]string, error) {
	b := bufio.NewScanner(r)
	var urls []string
	for b.Scan() {
		select {
		case <-ctx.Done():
			logger.Errorf("scan error: %v", ctx.Err())
			return nil, ctx.Err()
		default:
		}
		line := b.Text()

		if !net.IsValidURL(line) {
			logger.Warnf("invalid url: %s", line)
			continue
		}
		urls = append(urls, line)
	}
	logger.Errorf("file read", b.Err())
	return urls, b.Err()
}

func main() {
	args, err := args.ParseArgs()
	if err != nil {
		logger.Errorf("ParseArgs: %v", err)
		flag.Usage()
		return
	}

	f, err := os.Open(*args.File)
	if err != nil {
		logger.Errorf("file open: %v", err)
		flag.Usage()
		return
	}
	defer f.Close()

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(*args.Timeout)*time.Second)
	defer cancel()

	a := NewAggregator()
	urls, err := a.ProcessStream(ctx, f)
	if err != nil {
		logger.Errorf("process stream: %v", err)
		return
	}
	net.FetchAll(ctx, urls, *args.Worker)
	fmt.Println(a.String())
}
