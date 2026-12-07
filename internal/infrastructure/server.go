package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"

	"smsservice/internal/application"
	"smsservice/internal/inbound"
	"smsservice/internal/outbound"
)

func Run(ctx context.Context, config Config, logOutput io.Writer) error {
	parse := application.NewParseSMS(outbound.NewRules())
	requestLog := outbound.NewRequestLog(logOutput, config.Version)
	api := inbound.NewAPI(parse, requestLog, config.Token, config.MaxTextBytes, config.MaxBodyBytes)
	server := &http.Server{
		Addr:              config.Address,
		Handler:           api.Handler(),
		ReadTimeout:       config.ReadTimeout,
		ReadHeaderTimeout: config.ReadTimeout,
		WriteTimeout:      config.WriteTimeout,
		IdleTimeout:       config.IdleTimeout,
		// Raw net/http error lines may include a peer address or a panic value.
		ErrorLog: log.New(io.Discard, "", 0),
	}
	result := make(chan error, 1)
	go func() { result <- server.ListenAndServe() }()

	select {
	case err := <-result:
		return serveError(err)
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), config.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			return errors.Join(fmt.Errorf("shutdown HTTP: %w", err), server.Close())
		}
		return serveError(<-result)
	}
}

func serveError(err error) error {
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return fmt.Errorf("serve HTTP: %w", err)
}
