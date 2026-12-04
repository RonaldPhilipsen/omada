package device

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// decodeBody decodes a JSON response body into dst.
func decodeBody(t *testing.T, resp *http.Response, dst any) {
	t.Helper()
	defer func() { _ = resp.Body.Close() }()
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		t.Fatalf("decoding response body: %v", err)
	}
}

// checkEnvelope asserts the standard {errorCode, msg} success envelope.
func checkEnvelope(t *testing.T, code *int32, msg *string) {
	t.Helper()
	if code == nil {
		t.Fatal("errorCode = nil, want 0")
	}
	if *code != 0 {
		t.Errorf("errorCode = %d, want 0", *code)
	}
	if msg == nil {
		t.Fatal("msg = nil, want OK")
	}
	if *msg != "OK" {
		t.Errorf("msg = %q, want %q", *msg, "OK")
	}
}

// checkTotalRows asserts the totalRows field of a grid result.
func checkTotalRows(t *testing.T, got *int64, want int64) {
	t.Helper()
	if got == nil {
		t.Fatal("totalRows = nil, want non-nil")
	}
	if *got != want {
		t.Errorf("totalRows = %d, want %d", *got, want)
	}
}

// checkString asserts a non-nil string field.
func checkString(t *testing.T, name string, got *string, want string) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s = nil, want %q", name, want)
	}
	if *got != want {
		t.Errorf("%s = %q, want %q", name, *got, want)
	}
}

// checkInt32 asserts a non-nil int32 field.
func checkInt32(t *testing.T, name string, got *int32, want int32) {
	t.Helper()
	if got == nil {
		t.Fatalf("%s = nil, want %d", name, want)
	}
	if *got != want {
		t.Errorf("%s = %d, want %d", name, *got, want)
	}
}

// TestExportMspAddFailDevicesGET covers ExportMspAddFailDevices: a GET with path and query parameters.
func TestExportMspAddFailDevicesGET(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %q, want %q", r.Method, http.MethodGet)
		}
		if r.URL.Path != "/openapi/v1/msp/msp-1/customers/cust-1/devices/add/op-1/export" {
			t.Errorf("path = %q, want %q", r.URL.Path, "/openapi/v1/msp/msp-1/customers/cust-1/devices/add/op-1/export")
		}
		if got := r.URL.Query().Get("format"); got != "0" {
			t.Errorf("format = %q, want %q", got, "0")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"errorCode":0,"msg":"OK","result":{"ok":true}}`)
	}))
	t.Cleanup(srv.Close)

	c, err := NewClient(srv.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	resp, err := c.ExportMspAddFailDevices(context.Background(), "msp-1", "cust-1", "op-1", &ExportMspAddFailDevicesParams{Format: 0})
	if err != nil {
		t.Fatalf("ExportMspAddFailDevices: %v", err)
	}
	var env OperationResponse
	decodeBody(t, resp, &env)
	checkEnvelope(t, env.ErrorCode, env.Msg)
	if env.Result == nil {
		t.Fatal("result = nil, want non-nil")
	}
	if got, _ := (*env.Result)["ok"].(bool); !got {
		t.Errorf("result.ok = %v, want true", (*env.Result)["ok"])
	}
}

// TestRetryAddDeviceByMspPOST covers RetryAddDeviceByMsp: a POST with a JSON request body.
func TestRetryAddDeviceByMspPOST(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %q, want %q", r.Method, http.MethodPost)
		}
		want := "/openapi/v1/msp/msp-1/customers/cust-1/sites/site-1/devices/AA-BB-CC-DD-EE-FF/add/retry"
		if r.URL.Path != want {
			t.Errorf("path = %q, want %q", r.URL.Path, want)
		}
		var body struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decoding request body: %v", err)
		} else if body.Username != "admin" || body.Password != "secret" {
			t.Errorf("body = %+v, want username admin and password secret", body)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"errorCode":0,"msg":"OK","result":{"preConfigRetryType":1}}`)
	}))
	t.Cleanup(srv.Close)

	user, pass := "admin", "secret"
	c, err := NewClient(srv.URL)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	resp, err := c.RetryAddDeviceByMsp(context.Background(), "msp-1", "cust-1", "site-1", "AA-BB-CC-DD-EE-FF", RetryAddDeviceOpenApiVO{Username: &user, Password: &pass})
	if err != nil {
		t.Fatalf("RetryAddDeviceByMsp: %v", err)
	}
	var env OperationResponseRetryAddDeviceRespOpenApiVO
	decodeBody(t, resp, &env)
	checkEnvelope(t, env.ErrorCode, env.Msg)
	if env.Result == nil || env.Result.PreConfigRetryType == nil || *env.Result.PreConfigRetryType != 1 {
		t.Fatalf("result = %+v, want preConfigRetryType 1", env.Result)
	}
}
