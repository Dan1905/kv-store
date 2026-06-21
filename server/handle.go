package server

import (
	"bufio"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"kv-store/persistence"
	"kv-store/store"
)

// handleConn reads line-delimited commands from a single TCP connection.
// Protocol (newline-terminated, space-separated):
//
//	SET <key> <value>
//	SET <key> <value> TTL <seconds>
//	GET <key>
//	DELETE <key>
func handleConn(conn net.Conn, s *store.Store, aof *persistence.AOF) {
	defer conn.Close()

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		response := dispatch(line, s, aof)
		fmt.Fprintf(conn, "%s\n", response)
	}
}

func dispatch(line string, s *store.Store, aof *persistence.AOF) string {
	parts := strings.Fields(line)
	if len(parts) == 0 {
		return "ERR empty command"
	}

	cmd := strings.ToUpper(parts[0])

	switch cmd {
	case "SET":
		return handleSet(parts[1:], s, aof)
	case "GET":
		return handleGet(parts[1:], s)
	case "DELETE":
		return handleDelete(parts[1:], s, aof)
	default:
		return fmt.Sprintf("ERR unknown command %q", cmd)
	}
}

// SET <key> <value> [TTL <seconds>]
func handleSet(args []string, s *store.Store, aof *persistence.AOF) string {
	if len(args) < 2 {
		return "ERR SET requires key and value"
	}

	key := args[0]
	var ttl time.Duration

	// check for optional TTL <seconds> suffix
	// SET mykey myval TTL 30
	if len(args) == 4 && strings.ToUpper(args[2]) == "TTL" {
		secs, err := strconv.Atoi(args[3])
		if err != nil || secs <= 0 {
			return "ERR TTL must be positive integer"
		}
		ttl = time.Duration(secs) * time.Second
	} else if len(args) != 2 {
		return "ERR SET syntax: SET <key> <value> [TTL <seconds>]"
	}

	value := args[1]
	s.Set(key, value, ttl)

	// persist to AOF
	if aof != nil {
		aof.Write(strings.Join(append([]string{"SET"}, args...), " "))
	}

	return "OK"
}

// GET <key>
func handleGet(args []string, s *store.Store) string {
	if len(args) != 1 {
		return "ERR GET requires exactly one key"
	}

	val, ok := s.Get(args[0])
	if !ok {
		return "NIL"
	}
	return val
}

// DELETE <key>
func handleDelete(args []string, s *store.Store, aof *persistence.AOF) string {
	if len(args) != 1 {
		return "ERR DELETE requires exactly one key"
	}

	deleted := s.Delete(args[0])
	if !deleted {
		return "NIL"
	}

	if aof != nil {
		aof.Write(fmt.Sprintf("DELETE %s", args[0]))
	}

	return "OK"
}