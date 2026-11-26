package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"project/simple/boot"
	"project/simple/router/middleware"
	"project/simple/router/party"

	"github.com/aarioai/aago/aa"
	"github.com/aarioai/aago/aa/aconfig"
	"github.com/aarioai/aago/aa/acontext"
	"github.com/aarioai/aago/aa/ae"
	"github.com/aarioai/aago/aa/alog"
	"github.com/aarioai/aago/aa/httpsvr"
)

type scenario struct {
	Name   string
	Method string
	Path   string // may contain %d
	Body   string
	Auth   bool
	CT     string
}

type result struct {
	Name       string  `json:"name"`
	Method     string  `json:"method"`
	Path       string  `json:"path"`
	Workers    int     `json:"workers"`
	DurationS  float64 `json:"duration_sec"`
	Requests   int64   `json:"requests"`
	OK         int64   `json:"ok"`
	Errors     int64   `json:"errors"`
	Non2xx     int64   `json:"non_2xx"`
	RPS        float64 `json:"rps"`
	LatencyAvg float64 `json:"latency_avg_ms"`
	LatencyP50 float64 `json:"latency_p50_ms"`
	LatencyP95 float64 `json:"latency_p95_ms"`
	LatencyP99 float64 `json:"latency_p99_ms"`
	Bytes      int64   `json:"bytes"`
}

func main() {
	configPath := flag.String("config", "./config/app-stress.yaml", "config path")
	workers := flag.Int("workers", 64, "concurrent workers per scenario")
	duration := flag.Duration("duration", 5*time.Second, "duration per scenario")
	out := flag.String("out", "./STRESS_REPORT.json", "json report path")
	flag.Parse()

	app := mustApp(*configPath)
	addr := "127.0.0.1:" + app.Config.GetString("app.aajs.port")
	ln, err := net.Listen("tcp", addr)
	ae.PanicOnErrs(err)

	rt := httpsvr.NewRouter()
	rt.UseHooks(app.HTTP)
	rt.UseRouter(httpsvr.Recover, httpsvr.RequestID) // no AccessLog under stress
	party.RegisterAaJS(app, rt, middleware.New(app))

	srv := &http.Server{Handler: rt}
	go func() { _ = srv.Serve(ln) }()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
		app.GlobalCancel()
	}()

	base := "http://" + addr
	waitReady(base + "/ping")

	scenarios := []scenario{
		{Name: "GET /ping", Method: http.MethodGet, Path: "/ping"},
		{Name: "GET /v1/ping", Method: http.MethodGet, Path: "/v1/ping"},
		{Name: "GET /v1/users/{uid}", Method: http.MethodGet, Path: "/v1/users/%d"},
		{Name: "GET /v1/users?page", Method: http.MethodGet, Path: "/v1/users?page=1&page_size=20"},
		{Name: "GET /v1/users/sex/{sex}", Method: http.MethodGet, Path: "/v1/users/sex/1?page=1"},
		{Name: "GET /v1/restful/{x}", Method: http.MethodGet, Path: "/v1/restful/hello"},
		{Name: "POST /v1/restful", Method: http.MethodPost, Path: "/v1/restful", Body: `say=hi`, CT: "application/x-www-form-urlencoded"},
		{Name: "PUT /v1/restful/{id}", Method: http.MethodPut, Path: "/v1/restful/%d", Body: `say=upd`, CT: "application/x-www-form-urlencoded"},
		{Name: "PATCH /v1/restful", Method: http.MethodPatch, Path: "/v1/restful", Body: `num=7`, CT: "application/x-www-form-urlencoded"},
		{Name: "DELETE /v1/restful", Method: http.MethodDelete, Path: "/v1/restful"},
		{Name: "HEAD /v1/restful", Method: http.MethodHead, Path: "/v1/restful"},
		{Name: "POST /v1/login", Method: http.MethodPost, Path: "/v1/login", Body: `account=12345&password=hello`, CT: "application/x-www-form-urlencoded"},
		{Name: "GET /v1/authed/users2", Method: http.MethodGet, Path: "/v1/authed/users2?uid=1,2,3", Auth: true},
		{Name: "POST /v1/authed/users", Method: http.MethodPost, Path: "/v1/authed/users", Body: `username=alice&age=20`, CT: "application/x-www-form-urlencoded", Auth: true},
		{Name: "PUT /v1/authed/users/{uid}", Method: http.MethodPut, Path: "/v1/authed/users/%d", Body: `username=bob&age=21`, CT: "application/x-www-form-urlencoded", Auth: true},
		{Name: "PATCH /v1/authed/users/{uid}", Method: http.MethodPatch, Path: "/v1/authed/users/%d", Body: `age=22`, CT: "application/x-www-form-urlencoded", Auth: true},
		{Name: "DELETE /v1/authed/users/{uid}", Method: http.MethodDelete, Path: "/v1/authed/users/%d", Auth: true},
		{Name: "mixed warmup paths", Method: "MIXED", Path: ""},
	}

	results := make([]result, 0, len(scenarios))
	fmt.Printf("Stress base=%s workers=%d duration=%s\n", base, *workers, *duration)
	for _, sc := range scenarios {
		r := runScenario(base, sc, *workers, *duration)
		results = append(results, r)
		fmt.Printf("%-28s rps=%8.0f  p50=%6.2fms  p95=%6.2fms  p99=%6.2fms  ok=%d err=%d\n",
			r.Name, r.RPS, r.LatencyP50, r.LatencyP95, r.LatencyP99, r.OK, r.Errors+r.Non2xx)
	}

	report := map[string]any{
		"project":    "demo/project/simple",
		"base_url":   base,
		"workers":    *workers,
		"duration_s": duration.Seconds(),
		"go_version": runtime.Version(),
		"cpus":       runtime.NumCPU(),
		"gomaxprocs": runtime.GOMAXPROCS(0),
		"os":         runtime.GOOS + "/" + runtime.GOARCH,
		"time":       time.Now().Format(time.RFC3339),
		"scenarios":  results,
	}
	b, _ := json.MarshalIndent(report, "", "  ")
	_ = os.WriteFile(*out, b, 0644)
	fmt.Printf("\nJSON report: %s\n", *out)
}

func mustApp(configPath string) *aa.App {
	cfg, err := aconfig.New(configPath, func(k, v string) (string, error) { return v, nil })
	ae.PanicOnErrs(err)
	ctx, cancel := acontext.WithCancel(acontext.Background())
	app := aa.New(ctx, cancel, cfg).WithLog(alog.NewDefaultLog(alog.LevelError))
	boot.Register(app)
	return app
}

func waitReady(url string) {
	client := &http.Client{Timeout: time.Second}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := client.Get(url)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == 200 {
				return
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	ae.Panic("server not ready: " + url)
}

func runScenario(base string, sc scenario, workers int, duration time.Duration) result {
	var (
		okCount   atomic.Int64
		errCount  atomic.Int64
		non2xx    atomic.Int64
		byteCount atomic.Int64
		latMu     sync.Mutex
		lats      []time.Duration
	)
	lats = make([]time.Duration, 0, 8192)

	client := &http.Client{
		Timeout: 5 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:        workers * 4,
			MaxIdleConnsPerHost: workers * 4,
			IdleConnTimeout:     30 * time.Second,
		},
	}

	deadline := time.Now().Add(duration)
	var wg sync.WaitGroup
	wg.Add(workers)
	start := time.Now()
	for w := 0; w < workers; w++ {
		go func(id int) {
			defer wg.Done()
			i := 0
			for time.Now().Before(deadline) {
				method, path, body, ct, auth := sc.Method, sc.Path, sc.Body, sc.CT, sc.Auth
				if sc.Method == "MIXED" {
					method, path, body, ct, auth = mixed(id, i)
				} else if strings.Contains(path, "%d") {
					path = fmt.Sprintf(path, id*100000+i+1)
				}
				i++
				url := base + path
				var bodyReader io.Reader
				if body != "" {
					bodyReader = bytes.NewBufferString(body)
				}
				req, err := http.NewRequest(method, url, bodyReader)
				if err != nil {
					errCount.Add(1)
					continue
				}
				if ct != "" {
					req.Header.Set("Content-Type", ct)
				}
				if auth {
					req.Header.Set("Authorization", "Bearer helloworld")
				}
				t0 := time.Now()
				resp, err := client.Do(req)
				elapsed := time.Since(t0)
				if err != nil {
					errCount.Add(1)
					continue
				}
				n, _ := io.Copy(io.Discard, resp.Body)
				_ = resp.Body.Close()
				latMu.Lock()
				if len(lats) < 200000 {
					lats = append(lats, elapsed)
				}
				latMu.Unlock()
				if resp.StatusCode >= 200 && resp.StatusCode < 300 {
					okCount.Add(1)
					byteCount.Add(n)
				} else {
					non2xx.Add(1)
				}
			}
		}(w)
	}
	wg.Wait()
	took := time.Since(start).Seconds()
	ok := okCount.Load()
	errs := errCount.Load()
	bad := non2xx.Load()
	total := ok + errs + bad

	sort.Slice(lats, func(i, j int) bool { return lats[i] < lats[j] })
	avg := 0.0
	for _, d := range lats {
		avg += float64(d.Microseconds())
	}
	if n := len(lats); n > 0 {
		avg = avg / float64(n) / 1000.0
	}

	return result{
		Name:       sc.Name,
		Method:     sc.Method,
		Path:       sc.Path,
		Workers:    workers,
		DurationS:  took,
		Requests:   total,
		OK:         ok,
		Errors:     errs,
		Non2xx:     bad,
		RPS:        float64(total) / took,
		LatencyAvg: avg,
		LatencyP50: percentile(lats, 50),
		LatencyP95: percentile(lats, 95),
		LatencyP99: percentile(lats, 99),
		Bytes:      byteCount.Load(),
	}
}

func mixed(id, i int) (method, path, body, ct string, auth bool) {
	switch i % 6 {
	case 0:
		return http.MethodGet, "/ping", "", "", false
	case 1:
		return http.MethodGet, "/v1/ping", "", "", false
	case 2:
		return http.MethodGet, fmt.Sprintf("/v1/users/%d", id*1000+i), "", "", false
	case 3:
		return http.MethodGet, "/v1/users?page=1&page_size=10", "", "", false
	case 4:
		return http.MethodPost, "/v1/login", "account=12345&password=hello", "application/x-www-form-urlencoded", false
	default:
		return http.MethodGet, "/v1/authed/users2?uid=1,2", "", "", true
	}
}

func percentile(lats []time.Duration, p int) float64 {
	if len(lats) == 0 {
		return 0
	}
	idx := len(lats) * p / 100
	if idx >= len(lats) {
		idx = len(lats) - 1
	}
	if idx < 0 {
		idx = 0
	}
	return float64(lats[idx].Microseconds()) / 1000.0
}
