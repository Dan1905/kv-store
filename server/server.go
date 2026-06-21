package server

import (
	"fmt"
	"log"
	"net"

	"kv-store/persistence"
	"kv-store/store"
)

type Server struct {
	listenAddr string
	store      *store.Store
	aof        *persistence.AOF
}

func NewServer(addr string, s *store.Store, aof *persistence.AOF) *Server {
	return &Server{
		listenAddr: addr,
		store:      s,
		aof:        aof,
	}
}

func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.listenAddr)
	if err != nil {
		return fmt.Errorf("failed to bind %s: %w", s.listenAddr, err)
	}
	defer ln.Close()

	log.Printf("kv-store listening on %s", s.listenAddr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			continue
		}
		// each client gets own goroutine
		go handleConn(conn, s.store, s.aof)
	}
}