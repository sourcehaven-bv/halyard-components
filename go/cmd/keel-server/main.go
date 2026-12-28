// Command keel-server serves Keel, the mockup of an app for people and promises,
// on this computer only.
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/sourcehaven-bv/halyard-components/go/keel"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:7730", "listen address, on this computer only")
	flag.Parse()
	if !keel.Loopback(*addr) {
		log.Fatal("keel-server: -addr must be on 127.0.0.1, localhost or [::1]")
	}
	// HALYARD_NOW fixes the clock for screenshots, as in the clients.
	var now func() time.Time
	if v := os.Getenv("HALYARD_NOW"); v != "" {
		at, err := time.Parse(time.RFC3339, v)
		if err != nil {
			log.Fatalf("keel-server: HALYARD_NOW: %v", err)
		}
		now = func() time.Time { return at.Local() }
	}
	h, err := keel.Handler(keel.New(now))
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Keel on http://%s with invented sample data; changes are lost when it stops", *addr)
	srv := &http.Server{Addr: *addr, Handler: h, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
