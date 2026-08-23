package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/lacsar712/brewferm/internal/config"
	"github.com/lacsar712/brewferm/internal/web"
)

func RunCLI() int {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	application, err := New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "init: %v\n", err)
		return 1
	}
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		handler, err := web.Handler(application)
		if err != nil {
			fmt.Fprintf(os.Stderr, "web: %v\n", err)
			return 1
		}
		fmt.Printf("brewferm HMI listening on %s\n", application.ListenAddr())
		srv := &http.Server{Addr: application.ListenAddr(), Handler: handler}
		if err := srv.ListenAndServe(); err != nil {
			fmt.Fprintf(os.Stderr, "serve: %v\n", err)
			return 1
		}
		return 0
	}
	if err := application.RunOnce(ctx); err != nil {
		if errors.Is(err, context.Canceled) {
			return 0
		}
		fmt.Fprintf(os.Stderr, "run: %v\n", err)
		return 1
	}
	fmt.Println(application.StatusLine())
	return 0
}
