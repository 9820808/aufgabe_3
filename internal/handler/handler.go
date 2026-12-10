package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"holdem/internal/domain"
	"holdem/internal/store"
)

// Server bündelt HTTP-Routing, Logging und die Laufzeitstatistik.
type Server struct {
	logger *log.Logger
	stats  *store.StatsStore
	seq    atomic.Uint64
}

// NewServer loggt nach out (in main: os.Stdout, S-L1).
func NewServer(out io.Writer, stats *store.StatsStore) *Server {
	return &Server{
		logger: log.New(out, "", log.Ldate|log.Ltime|log.Lmicroseconds),
		stats:  stats,
	}
}

// Routes liefert den HTTP-Handler mit allen Endpunkten.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/winprob", s.handleWinProb)
	mux.HandleFunc("/stats", s.handleStats)
	mux.HandleFunc("/health", s.handleHealth)
	return mux
}

// RequestID leitet die ID aus IP und Port des Callers ab, plus laufende Nummer (S-L3).
func (s *Server) RequestID(remoteAddr string) string {
	host, port, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host, port = remoteAddr, "?"
	}
	return fmt.Sprintf("%s:%s#%d", host, port, s.seq.Add(1))
}

func (s *Server) logf(reqID, format string, args ...any) {
	s.logger.Printf("[%s] "+format, append([]any{reqID}, args...)...)
}

func (s *Server) handleWinProb(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	reqID := s.RequestID(r.RemoteAddr)
	s.logf(reqID, "--> %s %s", r.Method, r.URL.Path)

	status := s.serveWinProb(w, r, reqID)
	s.logf(reqID, "<-- %d %s, total %s", status, http.StatusText(status), formatDuration(time.Since(start)))
}

// serveWinProb erledigt die Arbeit und liefert den HTTP-Status fürs Logging.
func (s *Server) serveWinProb(w http.ResponseWriter, r *http.Request, reqID string) int {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		return s.writeError(w, reqID, http.StatusMethodNotAllowed, fmt.Errorf("method %s not allowed, use POST", r.Method))
	}

	var req WinProbRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // S-A4
	if err := dec.Decode(&req); err != nil {
		return s.writeError(w, reqID, http.StatusBadRequest, fmt.Errorf("invalid JSON: %w", err))
	}
	s.logf(reqID, "    params: playerCards=%v board=%v noOfPlayers=%d iterations=%d countMethod=%q",
		req.PlayerCards, req.Board, req.NoOfPlayers, req.Iterations, req.CountMethod)

	mc, player, board, err := s.prepare(&req)
	if err != nil {
		return s.writeError(w, reqID, http.StatusBadRequest, err)
	}

	// S-L5: nur die reine Berechnung messen.
	calcStart := time.Now()
	prob, err := mc.CalcWinProb(player, board, req.NoOfPlayers)
	elapsed := time.Since(calcStart)
	if err != nil {
		return s.writeError(w, reqID, http.StatusBadRequest, err)
	}

	s.stats.Record(mc.Method(), mc.Iterations(), elapsed)
	s.logTiming(reqID, mc, player, board, req.NoOfPlayers, prob, elapsed)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, strconv.FormatFloat(prob, 'f', -1, 64)) // S-A1
	return http.StatusOK
}

// prepare wandelt den Request in Domain-Objekte um (S-V1 bis S-V6).
func (s *Server) prepare(req *WinProbRequest) (*domain.MonteCarlo, []domain.Card, []domain.Card, error) {
	evaluator, err := domain.NewEvaluator(req.CountMethod)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("countMethod: %w", err)
	}
	mc, err := domain.NewMonteCarlo(req.Iterations, evaluator)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("iterations: %w", err)
	}
	player, err := domain.ParseCards(req.PlayerCards)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("playerCards: %w", err)
	}
	board, err := domain.ParseCards(req.Board)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("board: %w", err)
	}
	return mc, player, board, nil
}

// logTiming gibt Ergebnis, Timing und den Vergleich der Verfahren aus (S-L5, S-L6).
func (s *Server) logTiming(reqID string, mc *domain.MonteCarlo, player, board []domain.Card, players int, prob float64, elapsed time.Duration) {
	perIter := time.Duration(int64(elapsed) / int64(mc.Iterations()))
	itersPerSec := float64(mc.Iterations()) / elapsed.Seconds()

	s.logf(reqID, "    calc:   %s %s vs %d opponent(s), method=%s, iterations=%d",
		domain.CardsString(player), domain.CardsString(board), players-1, mc.Method(), mc.Iterations())
	s.logf(reqID, "    result: winProb=%.4f (%.2f%%)", prob, prob*100)
	s.logf(reqID, "    timing: %-8s | total %12s | %10s/iter | %12s iter/s",
		mc.Method(), formatDuration(elapsed), formatDuration(perIter), formatThousands(itersPerSec))
	s.logf(reqID, "    compare: %s", s.comparison())
}

// comparison fasst die bisherigen Messungen beider Verfahren in einer Zeile zusammen.
func (s *Server) comparison() string {
	snap := s.stats.Snapshot()
	methods := make([]string, 0, len(snap))
	for m := range snap {
		methods = append(methods, m)
	}
	sort.Strings(methods)

	parts := make([]string, 0, len(methods)+1)
	for _, m := range methods {
		st := snap[m]
		parts = append(parts, fmt.Sprintf("%s avg %.0f ns/iter (%d req)", m, st.NsPerIteration, st.Requests))
	}
	n, a := snap[domain.MethodNorvig], snap[domain.Method2DArray]
	if n.Requests > 0 && a.Requests > 0 {
		if a.NsPerIteration <= n.NsPerIteration {
			parts = append(parts, fmt.Sprintf("=> 2darray is %.2fx faster", n.NsPerIteration/a.NsPerIteration))
		} else {
			parts = append(parts, fmt.Sprintf("=> norvig is %.2fx faster", a.NsPerIteration/n.NsPerIteration))
		}
	}
	if len(parts) == 0 {
		return "no data yet"
	}
	return strings.Join(parts, " | ")
}

func (s *Server) writeError(w http.ResponseWriter, reqID string, status int, err error) int {
	s.logf(reqID, "    error:  %v", err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
	return status
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	reqID := s.RequestID(r.RemoteAddr)
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		s.writeError(w, reqID, http.StatusMethodNotAllowed, fmt.Errorf("method %s not allowed, use GET", r.Method))
		return
	}
	s.logf(reqID, "--> GET /stats")
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(s.stats.Snapshot())
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "ok")
}

// formatDuration rundet auf sinnvolle Stellen, z. B. 12.345ms oder 812ns.
func formatDuration(d time.Duration) string {
	switch {
	case d >= time.Second:
		return d.Round(time.Millisecond).String()
	case d >= time.Millisecond:
		return d.Round(time.Microsecond).String()
	default:
		return d.String()
	}
}

// formatThousands formatiert eine Zahl mit Tausendertrennzeichen: 1234567 -> 1,234,567.
func formatThousands(f float64) string {
	s := strconv.FormatInt(int64(f+0.5), 10)
	var b strings.Builder
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(ch)
	}
	return b.String()
}
