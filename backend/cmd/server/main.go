package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cloudpsi-backend/configs"
	"cloudpsi-backend/internal/wire"
)

var (
	mainDepsFactory = defaultMainDeps
	mainRunner      = run
	mainFatalf      = log.Fatalf
)

type serverApplication interface {
	Start() error
	Stop() error
}

type mainDeps struct {
	withTimeout    func(context.Context, time.Duration) (context.Context, context.CancelFunc)
	loadConfig     func() *configs.Config
	newApplication func(context.Context, *configs.Config) (serverApplication, error)
	signalChan     func() chan os.Signal
	notifySignals  func(chan<- os.Signal, ...os.Signal)
}

func defaultMainDeps() mainDeps {
	return mainDeps{
		withTimeout: context.WithTimeout,
		loadConfig:  configs.Load,
		newApplication: func(ctx context.Context, cfg *configs.Config) (serverApplication, error) {
			return wire.NewApplication(ctx, cfg)
		},
		signalChan: func() chan os.Signal {
			return make(chan os.Signal, 1)
		},
		notifySignals: signal.Notify,
	}
}

func main() {
	if err := mainRunner(mainDepsFactory()); err != nil {
		mainFatalf("%v", err)
	}
}

func run(deps mainDeps) error {
	ctx, cancel := deps.withTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cfg := deps.loadConfig()
	app, err := deps.newApplication(ctx, cfg)
	if err != nil {
		return fmt.Errorf("init application failed: %w", err)
	}

	startErrCh := make(chan error, 1)
	go func() {
		startErrCh <- app.Start()
	}()

	sigChan := deps.signalChan()
	deps.notifySignals(sigChan, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigChan)

	select {
	case err := <-startErrCh:
		if err != nil {
			return fmt.Errorf("start server failed: %w", err)
		}
		return nil
	case sig := <-sigChan:
		log.Printf("received signal %s, stopping application", sig.String())
	}

	if err := app.Stop(); err != nil {
		return fmt.Errorf("stop application failed: %w", err)
	}

	return nil
}
