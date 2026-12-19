package args

import (
	"errors"
	"flag"
	"fmt"
	"os"
)

var (
	FileNotFountErr = errors.New("file not found")
)

type Args struct {
	File    *string
	Worker  *int
	Timeout *int
}

// file exsists
func fileExists(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, FileNotFountErr
		}
		// ex.) permission error
		return false, err
	}
	// file exsists
	return !info.IsDir(), nil
}

func ParseArgs() (*Args, error) {
	file := flag.String("f", "urls.txt", "path to urls txt file")
	workers := flag.Int("w", 3, "runs worker num")
	timeout := flag.Int("t", 2, "timeout (seconds)")
	flag.Parse()

	if exists, err := fileExists(*file); !exists || err != nil {
		return nil, fmt.Errorf("file arg error: %v", err)
	}

	if workers == nil || *workers <= 0 {
		return nil, errors.New("workers negative error")
	}

	if timeout == nil || *timeout <= 0 {
		return nil, errors.New("timeout negative error")
	}

	return &Args{file, workers, timeout}, nil
}
