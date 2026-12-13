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
)

type Summary struct {
	TotalRequests int
	StatusCounts  map[int]int
	TotalDuration int64
}

func parseLogLine(line string) (statusCode int, duration int64, err error) {
	parts := strings.Split(line, "\t")
	if len(parts) < 5 {
		return 0, 0, fmt.Errorf("invalid format: fields count = %d", len(parts))
	}

	code, err := strconv.Atoi(parts[3])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid status code: %w", err)
	}

	dur, err := strconv.ParseInt(parts[4], 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid duration: %w", err)
	}

	return code, dur, nil
}

func analyzeLog(r io.Reader) (*Summary, error) {
	scanner := bufio.NewScanner(r)
	summary := &Summary{
		StatusCounts: make(map[int]int),
	}

	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		code, dur, err := parseLogLine(line)
		if err != nil {
			log.Printf("warn: skip line (%v)", err)
			continue
		}

		summary.TotalRequests++
		summary.StatusCounts[code]++
		summary.TotalDuration += dur
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scanner error: %w", err)
	}

	return summary, nil
}

func main() {
	file := flag.String("file", "access.log", "chose your analyze file")
	flag.Parse()

	f, err := os.Open(*file)
	if err != nil {
		log.Println("open error:", err)
		return
	}
	defer f.Close()

	if sumamry, err := analyzeLog(f); err != nil {
		log.Println("analyzeLog error:", err)
		return
	} else {
		log.Printf("TotalRequests: %d\n", sumamry.TotalRequests)
		log.Printf("TotalRequests: %v\n", sumamry.StatusCounts)
		log.Printf("TotalDuration: %d\n", sumamry.TotalDuration)
	}

}
