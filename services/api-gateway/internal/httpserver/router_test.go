package httpserver

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStatusWriterRecordsFirstStatusOnly(t *testing.T) {
	recorder := httptest.NewRecorder()
	writer := &statusWriter{ResponseWriter: recorder, status: http.StatusOK}
	writer.WriteHeader(http.StatusCreated)
	writer.WriteHeader(http.StatusInternalServerError)

	if writer.status != http.StatusCreated || recorder.Code != http.StatusCreated {
		t.Fatalf("statusWriter status = %d, response code = %d", writer.status, recorder.Code)
	}
	if writer.Unwrap() != recorder {
		t.Fatal("Unwrap() did not return the underlying ResponseWriter")
	}
}

func TestStatusWriterWriteDefaultsToOK(t *testing.T) {
	recorder := httptest.NewRecorder()
	writer := &statusWriter{ResponseWriter: recorder, status: http.StatusOK}
	if _, err := writer.Write([]byte("ok")); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if writer.status != http.StatusOK || recorder.Code != http.StatusOK {
		t.Fatalf("statusWriter status = %d, response code = %d", writer.status, recorder.Code)
	}
}

func TestMaxRequestBodySizeStopsOversizedBody(t *testing.T) {
	var readErr error
	handler := maxRequestBodySize(4)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, readErr = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("12345"))
	handler.ServeHTTP(recorder, request)

	var maxBytesErr *http.MaxBytesError
	if !errors.As(readErr, &maxBytesErr) {
		t.Fatalf("body read error = %v, want *http.MaxBytesError", readErr)
	}
}
