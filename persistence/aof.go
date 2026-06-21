package persistence

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"
	"time"
)

// AOF is an append-only file logger for SET and DELETE commands.
// On startup, Replay() re-executes every logged command to restore state.
type AOF struct {
	mu   sync.Mutex
	file *os.File
}

// NewAOF opens (or creates) the AOF file at path for appending.
func NewAOF(path string) (*AOF, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("aof open %s: %w", path, err)
	}
	return &AOF{file: f}, nil
}

// Write appends a single command line to the AOF file.
// Calls from handler.go are concurrent — mutex protects the write.
func (a *AOF) Write(command string) {
	a.mu.Lock()
	defer a.mu.Unlock()

	_, err := fmt.Fprintf(a.file, "%s\n", command)
	if err != nil {
		log.Printf("aof write error: %v", err)
	}
}

// Close flushes and closes the underlying file.
func (a *AOF) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.file.Close()
}

// StoreWriter is the interface AOF replay needs from store.
// Keeps persistence package decoupled from store package.
type StoreWriter interface {
	Set(key, value string, ttl time.Duration)
	Delete(key string) bool
}

// Replay reads the AOF file at path and re-executes every SET/DELETE
// command against the provided store. Call once at startup before
// accepting connections.
func Replay(path string, s StoreWriter) error {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		// no AOF yet — fresh start, not an error
		return nil
	}
	if err != nil {
		return fmt.Errorf("aof replay open %s: %w", path, err)
	}
	defer f.Close()

	var replayed, skipped int
	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if err := replayLine(line, s); err != nil {
			log.Printf("aof replay skip %q: %v", line, err)
			skipped++
			continue
		}
		replayed++
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("aof replay scan: %w", err)
	}

	log.Printf("aof replay complete: %d applied, %d skipped", replayed, skipped)
	return nil
}

// replayLine parses and executes a single AOF line against the store.
func replayLine(line string, s StoreWriter) error {
	parts := strings.Fields(line)
	if len(parts) == 0 {
		return nil
	}

	cmd := strings.ToUpper(parts[0])

	switch cmd {
	case "SET":
		// SET <key> <value> [TTL <seconds>]
		if len(parts) < 3 {
			return fmt.Errorf("SET needs key and value")
		}
		key, value := parts[1], parts[2]
		var ttl time.Duration

		if len(parts) == 5 && strings.ToUpper(parts[3]) == "TTL" {
			secs, err := time.ParseDuration(parts[4] + "s")
			if err != nil {
				return fmt.Errorf("bad TTL %q", parts[4])
			}
			// TTL replayed as-is — key will expire from original deadline.
			// For production: store absolute expiry timestamps instead.
			ttl = secs
		}
		s.Set(key, value, ttl)

	case "DELETE":
		if len(parts) != 2 {
			return fmt.Errorf("DELETE needs exactly one key")
		}
		s.Delete(parts[1])

	default:
		return fmt.Errorf("unknown command %q", cmd)
	}

	return nil
}