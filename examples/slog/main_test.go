package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ZihxS/RespKit/resp"
)

func TestHandlerLogsClassificationOnly(t *testing.T) {
	engine, err := resp.New()
	if err != nil {
		t.Fatal(err)
	}
	const secret = "private database detail"
	cause := errors.New(secret)
	for _, tc := range []struct {
		mapper  string
		failure error
		code    string
		status  int
		level   slog.Level
	}{
		{
			mapper:  "app_error",
			failure: resp.NewError(resp.CodeResourceNotFound, http.StatusNotFound, resp.WithCause(cause)),
			code:    resp.CodeResourceNotFound,
			status:  http.StatusNotFound,
			level:   slog.LevelWarn,
		},
		{
			mapper:  "fallback",
			failure: cause,
			code:    resp.CodeInternalError,
			status:  http.StatusInternalServerError,
			level:   slog.LevelError,
		},
	} {
		t.Run(tc.mapper, func(t *testing.T) {
			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, nil))
			h := handler(engine, logger, func() error { return tc.failure })
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/items/1", nil))
			if strings.Contains(logs.String(), secret) || strings.Contains(rec.Body.String(), secret) {
				t.Fatal("private cause escaped into logs or response")
			}
			var record struct {
				Code   string
				Mapper string
				Status int
				Level  string
			}
			if err := json.Unmarshal(logs.Bytes(), &record); err != nil {
				t.Fatal(err)
			}
			if rec.Code != tc.status || record.Code != tc.code || record.Mapper != tc.mapper ||
				record.Status != tc.status || record.Level != tc.level.String() {
				t.Fatalf("HTTP %d, log %+v", rec.Code, record)
			}
		})
	}
}
