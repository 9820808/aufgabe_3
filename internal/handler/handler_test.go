package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"holdem/internal/store"
)

func newTestServer() (*Server, *bytes.Buffer) {
	var logs bytes.Buffer
	return NewServer(&logs, store.NewStatsStore()), &logs
}

func post(t *testing.T, srv *Server, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/winprob", strings.NewReader(body))
	req.RemoteAddr = "192.168.1.20:54321"
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, req)
	return rec
}

func TestWinProb_Success_S_A1(t *testing.T) {
	for _, method := range []string{"norvig", "2darray"} {
		t.Run(method, func(t *testing.T) {
			srv, _ := newTestServer()
			rec := post(t, srv, `{"playerCards":["Ah","Kh"],"board":["Qh","Jh","10h","2c","3d"],"noOfPlayers":4,"iterations":500,"countMethod":"`+method+`"}`)
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d, body %s", rec.Code, rec.Body)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q", ct)
			}
			var prob float64
			if err := json.Unmarshal(rec.Body.Bytes(), &prob); err != nil {
				t.Fatalf("body %q is not a JSON float: %v", rec.Body, err)
			}
			if prob != 1 {
				t.Errorf("prob = %v, want 1 (royal flush)", prob)
			}
		})
	}
}

func TestWinProb_DefaultIterations_And_TNotation_S_V5_S_C2(t *testing.T) {
	srv, logs := newTestServer()
	rec := post(t, srv, `{"playerCards":["7c","2d"],"board":["Ts","9s","8s"],"noOfPlayers":2,"countMethod":"2darray"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body)
	}
	if p, err := strconv.ParseFloat(rec.Body.String(), 64); err != nil || p < 0 || p > 1 {
		t.Errorf("unexpected body %q", rec.Body)
	}
	if !strings.Contains(logs.String(), "iterations=10000") {
		t.Errorf("expected default iterations=10000 in log:\n%s", logs)
	}
}

func TestWinProb_BadRequests_S_A2_S_A4(t *testing.T) {
	tests := []struct {
		name, body, wantErr string
	}{
		{"broken JSON", `{"playerCards":`, "invalid JSON"},
		{"unknown field S-A4", `{"playerCards":["Ah","Kh"],"noOfPlayer":2,"countMethod":"norvig"}`, "unknown field"},
		{"missing countMethod S-V6", `{"playerCards":["Ah","Kh"],"noOfPlayers":2}`, "countMethod"},
		{"invalid countMethod S-V6", `{"playerCards":["Ah","Kh"],"noOfPlayers":2,"countMethod":"fast"}`, "countMethod"},
		{"invalid card S-C5", `{"playerCards":["Ah","Kx"],"noOfPlayers":2,"countMethod":"norvig"}`, "playerCards"},
		{"invalid board card", `{"playerCards":["Ah","Kh"],"board":["1c","2c","3c"],"noOfPlayers":2,"countMethod":"norvig"}`, "board"},
		{"too many iterations S-V5", `{"playerCards":["Ah","Kh"],"noOfPlayers":2,"iterations":2000000,"countMethod":"norvig"}`, "iterations"},
		{"duplicate card S-V3", `{"playerCards":["Ah","Ah"],"noOfPlayers":2,"countMethod":"norvig"}`, "duplicate"},
		{"too few players S-V4", `{"playerCards":["Ah","Kh"],"noOfPlayers":1,"countMethod":"norvig"}`, "noOfPlayers"},
		{"bad board size S-V2", `{"playerCards":["Ah","Kh"],"board":["2c"],"noOfPlayers":2,"countMethod":"norvig"}`, "board"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, logs := newTestServer()
			rec := post(t, srv, tt.body)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status %d, want 400; body %s", rec.Code, rec.Body)
			}
			var resp map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
				t.Fatalf("error body not JSON: %q", rec.Body)
			}
			if !strings.Contains(resp["error"], tt.wantErr) {
				t.Errorf("error %q does not mention %q", resp["error"], tt.wantErr)
			}
			if !strings.Contains(logs.String(), "error:") {
				t.Errorf("validation error not logged:\n%s", logs)
			}
		})
	}
}

func TestWinProb_MethodNotAllowed_S_A3(t *testing.T) {
	srv, _ := newTestServer()
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/winprob", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status %d, want 405", rec.Code)
	}
}

func TestRequestID_S_L3(t *testing.T) {
	srv, _ := newTestServer()
	if got := srv.RequestID("10.0.0.5:40000"); got != "10.0.0.5:40000#1" {
		t.Errorf("got %q", got)
	}
	if got := srv.RequestID("10.0.0.5:40000"); got != "10.0.0.5:40000#2" {
		t.Errorf("second request on same connection: got %q", got)
	}
	if got := srv.RequestID("[::1]:8081"); got != "::1:8081#3" {
		t.Errorf("IPv6: got %q", got)
	}
}

// S-L1 bis S-L6: Alle Logzeilen tragen die requestid, Timing und Vergleich werden geloggt.
func TestLogging_S_L1_to_S_L6(t *testing.T) {
	srv, logs := newTestServer()
	body := `{"playerCards":["Ah","Kd"],"noOfPlayers":3,"iterations":300,"countMethod":"%s"}`
	post(t, srv, strings.Replace(body, "%s", "norvig", 1))
	post(t, srv, strings.Replace(body, "%s", "2darray", 1))

	lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
	linePattern := regexp.MustCompile(`^\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}\.\d{6} \[192\.168\.1\.20:54321#\d+\] `)
	for _, l := range lines {
		if !linePattern.MatchString(l) {
			t.Errorf("log line without timestamp/requestid: %q", l)
		}
	}
	out := logs.String()
	for _, want := range []string{
		"--> POST /winprob", "params:", "result: winProb=", "timing: norvig", "timing: 2darray",
		"/iter", "iter/s", "compare:", "x faster", "<-- 200 OK, total",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("log misses %q", want)
		}
	}
	t.Logf("sample log output:\n%s", out)
}

func TestStatsEndpoint_S_A5(t *testing.T) {
	srv, _ := newTestServer()
	post(t, srv, `{"playerCards":["Ah","Kd"],"noOfPlayers":2,"iterations":100,"countMethod":"norvig"}`)

	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/stats", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	var stats map[string]store.MethodStats
	if err := json.Unmarshal(rec.Body.Bytes(), &stats); err != nil {
		t.Fatalf("invalid JSON %q: %v", rec.Body, err)
	}
	if st := stats["norvig"]; st.Requests != 1 || st.Iterations != 100 || st.NsPerIteration <= 0 {
		t.Errorf("unexpected stats %+v", st)
	}
}

func TestHealth_S_A6(t *testing.T) {
	srv, _ := newTestServer()
	rec := httptest.NewRecorder()
	srv.Routes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
		t.Errorf("got %d %q", rec.Code, rec.Body)
	}
}

func TestFormatThousands(t *testing.T) {
	for in, want := range map[float64]string{0: "0", 999: "999", 1000: "1,000", 1234567: "1,234,567"} {
		if got := formatThousands(in); got != want {
			t.Errorf("formatThousands(%v) = %q, want %q", in, got, want)
		}
	}
}
