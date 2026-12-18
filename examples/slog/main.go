// Run with go run ./examples/slog. Both requests stay in memory.
package main

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"

	"github.com/ZihxS/RespKit/resp"
)

func handler(engine *resp.Engine, logger *slog.Logger, lookup func() error) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := lookup()
		if err == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		diagnostic := engine.Inspect(err)
		level := slog.LevelWarn
		if diagnostic.HTTPStatus >= http.StatusInternalServerError {
			level = slog.LevelError
		}
		// Allow only classification fields. Causes and request data stay private.
		logger.LogAttrs(r.Context(), level, "lookup failed",
			slog.String("code", diagnostic.ErrorCode),
			slog.Int("status", diagnostic.HTTPStatus),
			slog.String("mapper", diagnostic.Mapper),
		)
		if writeErr := engine.Fail(resp.HTTP(w, r), err); writeErr != nil {
			logger.ErrorContext(r.Context(), "could not write error response")
		}
	})
}

func run(output io.Writer) error {
	engine, err := resp.New()
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewJSONHandler(output, nil))
	for _, failure := range []error{
		resp.NewError(resp.CodeResourceNotFound, http.StatusNotFound),
		errors.New("private storage error"),
	} {
		h := handler(engine, logger, func() error { return failure })
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/items/1", nil))
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		slog.Error("could not initialize RespKit")
		os.Exit(1)
	}
}
