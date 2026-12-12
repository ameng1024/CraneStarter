// Package testhttp checks HTTP status and the application's JSON envelope independently.
package testhttp

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"
)

// API exercises an in-process handler. No listener or external HTTP client is used.
type API struct {
	T       *testing.T
	Handler http.Handler
}

// JSON submits a JSON body and decodes the data field of a successful response.
func (a API) JSON(method, path string, body, result any) {
	a.T.Helper()
	a.Do(a.request(method, path, body), 0, result)
}

// Reject checks an expected business error, including cases where the transport status is 200.
func (a API) Reject(method, path string, body any, code int) {
	a.T.Helper()
	a.Do(a.request(method, path, body), code, nil)
}

func (a API) request(method, path string, body any) *http.Request {
	a.T.Helper()
	var data []byte
	if body != nil {
		var err error
		data, err = json.Marshal(body)
		require.NoError(a.T, err)
	}
	req := httptest.NewRequestWithContext(a.T.Context(), method, path, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	return req
}

func (a API) Do(req *http.Request, code int, result any) {
	t := a.T
	t.Helper()
	rec := httptest.NewRecorder()
	a.Handler.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code, "%s %s", req.Method, req.URL)
	var envelope struct {
		Code    *int            `json:"code"`
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &envelope), "%s %s", req.Method, req.URL)
	require.NotNil(t, envelope.Code, "%s %s", req.Method, req.URL)
	require.Equal(t, code, *envelope.Code, "%s %s: %s", req.Method, req.URL, envelope.Message)
	if code != 0 {
		require.NotEmpty(t, envelope.Message)
	}
	if result != nil {
		require.NotEmpty(t, envelope.Data)
		require.NotEqual(t, "null", string(envelope.Data))
		// Reused destinations must not retain fields omitted by a later response.
		dst := reflect.ValueOf(result)
		require.True(t, dst.Kind() == reflect.Pointer && !dst.IsNil(), "expected a non-nil result pointer")
		dst.Elem().SetZero()
		require.NoError(t, json.Unmarshal(envelope.Data, result), "%s %s", req.Method, req.URL)
	}
}
