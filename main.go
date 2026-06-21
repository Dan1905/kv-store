package main

import (
	"log"
	"time"

	"kv-store/persistence"
	"kv-store/server"
	"kv-store/store"
)

const (
	listenAddr = ":6379"
	aofPath    = "kv.aof"
)

func main() {
	s := store.NewStore()

	aof, err := persistence.NewAOF(aofPath)
	if err != nil {
		log.Fatalf("failed to open aof: %v", err)
	}
	defer aof.Close()

	// restore state from disk before accepting any connections
	if err := persistence.Replay(aofPath, s); err != nil {
		log.Fatalf("failed to replay aof: %v", err)
	}

	// background goroutine — sweeps expired keys every 1s
	go store.StartTTLSweeper(s, 1*time.Second)

	srv := server.NewServer(listenAddr, s, aof)
	if err := srv.Start(); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}