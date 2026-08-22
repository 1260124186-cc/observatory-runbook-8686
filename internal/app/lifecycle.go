package app

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

func Run(ctx context.Context, a *App) error {
	srv := &http.Server{Addr: a.Config.Address, Handler: a.Handler, ReadHeaderTimeout: 3 * time.Second}
	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	select {
	case err := <-done:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdown); err != nil {
			return fmt.Errorf("shutdown: %w", err)
		}
		return ctx.Err()
	}
}
