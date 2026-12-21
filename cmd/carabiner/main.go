// Command carabiner serves product RPCs and supervises optional workers.
package main

import (
	"context"
	"github.com/anaregdesign/carabiner/internal/host"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := host.Run(ctx); err != nil {
		log.Fatal(err)
	}
}
