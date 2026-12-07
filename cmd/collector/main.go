// Command collector receives OTLP over gRPC, stores it in ClickHouse and Postgres,
// and polls the MySQL and MongoDB sample targets.
package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
	colmetrics "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	coltrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"

	"github.com/mini4141/go-observability-platform/internal/collector"
	"github.com/mini4141/go-observability-platform/internal/store"
	"github.com/mini4141/go-observability-platform/internal/targets"
	"github.com/mini4141/go-observability-platform/internal/telemetry"
)

func main() {
	log := telemetry.Logger("collector")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	ch, err := store.OpenClickHouse(ctx, telemetry.Getenv("CLICKHOUSE_ADDR", "localhost:9000"),
		telemetry.Getenv("CLICKHOUSE_DB", "default"), telemetry.Getenv("CLICKHOUSE_USER", "default"), os.Getenv("CLICKHOUSE_PASSWORD"))
	if err != nil {
		log.Error("clickhouse", "err", err)
		os.Exit(1)
	}
	pg, err := store.OpenPostgres(ctx, os.Getenv("POSTGRES_DSN"))
	if err != nil {
		log.Error("postgres", "err", err)
		os.Exit(1)
	}

	reg := prometheus.NewRegistry()
	reg.MustRegister(prometheus.NewGoCollector())
	srv := collector.New(ch, pg, log, reg)
	up := prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "target_up", Help: "1 when the monitored database answers."}, []string{"target"})
	reg.MustRegister(up)

	gs := grpc.NewServer()
	coltrace.RegisterTraceServiceServer(gs, srv)
	colmetrics.RegisterMetricsServiceServer(gs, &collector.MetricsServer{S: srv})
	lis, err := net.Listen("tcp", telemetry.Getenv("OTLP_ADDR", ":4317"))
	if err != nil {
		log.Error("listen", "err", err)
		os.Exit(1)
	}
	go func() { _ = gs.Serve(lis) }()

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := ch.Ping(r.Context()); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ok"))
	})
	hs := &http.Server{Addr: telemetry.Getenv("HTTP_ADDR", ":9464"), Handler: mux}
	go func() { _ = hs.ListenAndServe() }()

	mysqlDSN, mongoURI := os.Getenv("MYSQL_DSN"), os.Getenv("MONGO_URI")
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	log.Info("collector started")
	for {
		var rs []targets.Result
		cctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		if mysqlDSN != "" {
			rs = append(rs, targets.CheckMySQL(cctx, mysqlDSN))
		}
		if mongoURI != "" {
			rs = append(rs, targets.CheckMongo(cctx, mongoURI))
		}
		for _, r := range rs {
			v := 0.0
			if r.Up {
				v = 1
			}
			up.WithLabelValues(r.Target).Set(v)
			log.Info("target check", "target", r.Target, "up", r.Up, "objects", r.Value)
		}
		if err := ch.InsertMetrics(cctx, targets.Metrics(rs, time.Now().UTC())); err != nil {
			log.Error("insert target metrics", "err", err)
		}
		cancel()
		select {
		case <-ctx.Done():
			gs.GracefulStop()
			_ = hs.Shutdown(context.Background())
			return
		case <-tick.C:
		}
	}
}
