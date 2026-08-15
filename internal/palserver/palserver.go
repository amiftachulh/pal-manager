package palserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/amiftachulh/pal-manager/internal/config"
)

type PalServer struct {
	settings           *OptionSettings
	apiBaseURL         string
	executablePath     string
	stateDir           string
	enableAutoShutdown bool
	autoShutdownAfter  time.Duration
	httpClient         *http.Client
	state              atomic.Int32
	metrics            Metrics
	pollFailCount      int
	resume             chan struct{}
	emptySince         int64
	callbacksMu        sync.Mutex
	statusCallbacks    []func(ServerStatus)
}

func New(cfg config.Server) (*PalServer, error) {
	settingsPath := filepath.Join(cfg.Path, "Pal", "Saved", "Config", "LinuxServer", "PalWorldSettings.ini")
	settings, err := LoadFile(settingsPath)
	if err != nil {
		return nil, err
	}

	apiBaseURL := fmt.Sprintf("http://localhost:%d/v1/api", settings.RESTAPIPort)

	s := &PalServer{
		settings:           settings,
		apiBaseURL:         apiBaseURL,
		executablePath:     filepath.Join(cfg.Path, "PalServer.sh"),
		stateDir:           config.GetStateDir(),
		enableAutoShutdown: cfg.EnableAutoShutdown,
		autoShutdownAfter:  time.Duration(cfg.AutoShutdownIdleMinutes) * time.Minute,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		resume: make(chan struct{}, 1),
	}

	s.state.Store(int32(StateLoading))

	return s, nil
}

var (
	ErrUnauthorized  = errors.New("invalid admin password")
	ErrRequestFailed = errors.New("request failed")
)

func (s *PalServer) Start() error {
	if !s.state.CompareAndSwap(int32(StateOffline), int32(StateStarting)) {
		return ErrInvalidTransition
	}
	s.notifyStatus()

	cmd := exec.Command(s.executablePath)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid: true,
	}
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard

	err := cmd.Start()
	if err != nil {
		s.state.Store(int32(StateOffline))
		return err
	}

	go func() {
		_ = cmd.Wait()
	}()

	select {
	case s.resume <- struct{}{}:
	default:
	}

	return nil
}

type ShutdownRequest struct {
	WaitTime int    `json:"waittime"`
	Message  string `json:"message"`
}

func (s *PalServer) Stop(ctx context.Context) error {
	if !s.state.CompareAndSwap(int32(StateOnline), int32(StateStopping)) {
		return ErrInvalidTransition
	}
	s.notifyStatus()

	url := s.apiBaseURL + "/shutdown"
	payload := ShutdownRequest{
		WaitTime: 1,
		Message:  "Shutting down server",
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth("admin", s.settings.AdminPassword)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusUnauthorized {
			return ErrUnauthorized
		}
		return ErrRequestFailed
	}

	return nil
}

type Metrics struct {
	ServerFPS        int     `json:"serverfps"`
	CurrentPlayerNum int     `json:"currentplayernum"`
	ServerFrameTime  float64 `json:"serverframetime"`
	MaxPlayerNum     int     `json:"maxplayernum"`
	Uptime           int     `json:"uptime"`
	BaseCampNum      int     `json:"basecampnum"`
	Days             int     `json:"days"`
}

func (s *PalServer) getMetrics(ctx context.Context) (Metrics, error) {
	url := s.apiBaseURL + "/metrics"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Metrics{}, err
	}
	req.SetBasicAuth("admin", s.settings.AdminPassword)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return Metrics{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusUnauthorized {
			return Metrics{}, ErrUnauthorized
		}
		return Metrics{}, ErrRequestFailed
	}

	var metrics Metrics
	err = json.NewDecoder(resp.Body).Decode(&metrics)
	if err != nil {
		return Metrics{}, err
	}

	return metrics, nil
}

type ServerStatus struct {
	State   ServerState `json:"state"`
	Metrics *Metrics    `json:"metrics"`
}

func (s *PalServer) GetStatus() ServerStatus {
	var metrics *Metrics
	state := ServerState(s.state.Load())
	if state == StateOnline {
		metrics = &s.metrics
	}
	return ServerStatus{
		State:   state,
		Metrics: metrics,
	}
}

func (s *PalServer) OnStatus(fn func(ServerStatus)) {
	s.callbacksMu.Lock()
	defer s.callbacksMu.Unlock()
	s.statusCallbacks = append(s.statusCallbacks, fn)
}

func (s *PalServer) notifyStatus() {
	s.callbacksMu.Lock()
	callbacks := make([]func(ServerStatus), len(s.statusCallbacks))
	copy(callbacks, s.statusCallbacks)
	s.callbacksMu.Unlock()

	status := s.GetStatus()
	for _, fn := range callbacks {
		fn(status)
	}
}

func (s *PalServer) PollMetrics(ctx context.Context) {
	m, err := s.getMetrics(ctx)
	if err != nil {
		s.state.Store(int32(StateOffline))
	} else {
		s.metrics = m
		s.state.Store(int32(StateOnline))
	}
	s.notifyStatus()

	const (
		interval         = 10 * time.Second
		maxFails         = 10
		offlineThreshold = 3
	)

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		tickC := ticker.C

		for {
			select {
			case <-ctx.Done():
				return

			case <-s.resume:
				s.pollFailCount = 0
				ticker.Reset(interval)
				tickC = ticker.C

			case <-tickC:
				m, err := s.getMetrics(ctx)
				if err != nil {
					s.pollFailCount++
					s.state.CompareAndSwap(int32(StateStopping), int32(StateOffline))

					// Set the server state to offline if the poll fail count exceeds the offline threshold
					if s.pollFailCount >= offlineThreshold {
						s.state.CompareAndSwap(int32(StateOnline), int32(StateOffline))
					}

					if s.pollFailCount >= maxFails {
						ticker.Stop()
						tickC = nil
						// Set the server state to offline if the poll fail count exceeds the max fails
						s.state.CompareAndSwap(int32(StateStarting), int32(StateOffline))
					}

					s.notifyStatus()
					continue
				}

				s.pollFailCount = 0
				s.metrics = m

				for {
					st := s.state.Load()
					if st == int32(StateStopping) {
						break
					}
					if s.state.CompareAndSwap(st, int32(StateOnline)) {
						break
					}
				}
				s.notifyStatus()

				if s.enableAutoShutdown {
					s.checkAutoShutdown(ctx, m)
				}
			}
		}
	}()
}

func (s *PalServer) checkAutoShutdown(ctx context.Context, m Metrics) {
	if m.CurrentPlayerNum > 0 {
		s.emptySince = 0
		return
	}

	now := time.Now().UnixNano()
	if s.emptySince == 0 {
		s.emptySince = now
		return
	}

	if time.Duration(now-s.emptySince) < s.autoShutdownAfter {
		return
	}

	s.emptySince = 0
	go func() {
		err := s.Stop(ctx)
		if err != nil && !errors.Is(err, ErrInvalidTransition) {
			fmt.Printf("Auto shutdown failed: %v\n", err)
		}
	}()
}
