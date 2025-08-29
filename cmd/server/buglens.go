package main

import (
	"BugLens/internal/infrastructure/influxdb"
	"BugLens/internal/infrastructure/logger"
	"BugLens/internal/pkg/config"
	"errors"
	"github.com/InfluxCommunity/influxdb3-go/v2/influxdb3"
	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

type InternalConnections struct {
	InfluxConn *influxdb3.Client
	//Redis
}

type Buglens struct {
	Config      *config.Config
	Logger      *zap.Logger
	CtxChan     *chan os.Signal
	Connections InternalConnections
	HTTPServer  *http.Server
}

func NewBugLens(config *config.Config, isProd bool) (*Buglens, error) {
	// Logger Init
	newLogger, err := logger.NewLogger(isProd, config.LoggerConfig)
	if err != nil {
		return nil, err
	}

	sugar := newLogger.Sugar()

	// set signals
	ctxChan := make(chan os.Signal, 1)
	signal.Notify(ctxChan, syscall.SIGINT, syscall.SIGTERM)

	// Influxdb3 client with connection pool
	sugar.Info("Creating new influxdb client")
	influxClient, err := influxdb.NewClient(config.InfluxDBConfig)
	if err != nil {
		return nil, err
	}

	// create http server and its mux of endpoints
	mux := NewMux()
	srv := newHTTPServer(mux)

	buglens := &Buglens{
		Config:  config,
		Logger:  newLogger,
		CtxChan: &ctxChan,
		Connections: InternalConnections{
			InfluxConn: influxClient,
		},
		HTTPServer: srv,
	}

	return buglens, err
}

func newHTTPServer(mux *chi.Mux) *http.Server {
	return &http.Server{
		Addr:    ":8080", // host:port to bind
		Handler: mux,     // chi router or any http.Handler
		//TLSConfig:         myTLSConfig,       // custom TLS (certs, ciphers, ALPN, etc.) TODO
		ReadTimeout:       15 * time.Second,  // whole request read deadline
		ReadHeaderTimeout: 5 * time.Second,   // just headers
		WriteTimeout:      30 * time.Second,  // writing response
		IdleTimeout:       120 * time.Second, // keep-alive timeout
		MaxHeaderBytes:    1 << 20,           // limit header size (1MB here)
		//ErrorLog:          myStdLogger,       // log internal server errors TODO
		//BaseContext: func(l net.Listener) context.Context {
		//	return context.WithValue(context.Background(), "serverName", "Buglens")
		//},
		//ConnContext: func(ctx context.Context, c net.Conn) context.Context {
		//	return context.WithValue(ctx, "remoteAddr", c.RemoteAddr().String())
		//},
	}
}

func (b *Buglens) Run() error {
	sugar := b.Logger.Sugar()
	defer func() {
		if err := recover(); err != nil {
			sugar.Error(err)
		}
	}()
	defer func() {
		if err := b.Logger.Sync(); err != nil {
			// zap have errors in linux like systems, if we are using standard outputs
			if !errors.Is(err, syscall.EINVAL) && !errors.Is(err, syscall.ENOTTY) {
				b.Logger.Sugar().Warnw("logger sync error", "err", err)
			}
		}
	}()
	sugar.Info("Starting Buglens.....")
	// create indexes and databases

	// start API server
	go func() {
		server := b.HTTPServer
		tlsConfig := b.Config.ServerConfig.TLSConfig
		var serverErr error

		if tlsConfig.Enabled {
			serverErr = server.ListenAndServeTLS(tlsConfig.CertFile, tlsConfig.KeyFile)
		} else {
			serverErr = server.ListenAndServe()
		}
		if serverErr != nil {

		}
	}()
	
	//select {
	//case err := <-errCh:
	//	sugar.Errorw("http server error", "err", err)
	//	_ = b.shutdownServer(10 * time.Second)
	//	return err
	//case sig := <-*b.CtxChan:
	//	sugar.Infow("shutdown signal received", "signal", sig.String())
	//	return b.shutdownServer(10 * time.Second)
	//}

	return nil
}

// Shutdown process that shutdowns the app
func (b *Buglens) Shutdown() {
	// close influxdb
	if err := b.Connections.InfluxConn.Close(); err != nil {
		b.Logger.Sugar().Warn(err)
	}

	// close logger
	if err := b.Logger.Sync(); err != nil {
		b.Logger.Sugar().Warn(err)
	}

	return
}
