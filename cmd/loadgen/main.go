// Command loadgen produces steady synthetic traffic against catalog-api so
// that dashboards and SLO alerts have data to work with in the local stack.
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	target := flag.String("target", envOr("TARGET", "http://localhost:8080"), "base URL of catalog-api")
	rps := flag.Int("rps", 20, "requests per second")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	client := &http.Client{Timeout: 5 * time.Second}
	ids := []string{"sku-001", "sku-002", "sku-003", "sku-004", "sku-404"}
	tick := time.NewTicker(time.Second / time.Duration(max(*rps, 1)))
	defer tick.Stop()
	slog.Info("generating load", "target", *target, "rps", *rps)

	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			path := "/v1/products"
			if rand.IntN(3) > 0 {
				path = fmt.Sprintf("/v1/products/%s", ids[rand.IntN(len(ids))])
			}
			go func() {
				res, err := client.Get(*target + path)
				if err != nil {
					return
				}
				_, _ = io.Copy(io.Discard, res.Body)
				_ = res.Body.Close()
			}()
		}
	}
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
