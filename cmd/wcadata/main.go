package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/bryanlundberg/wcadata/internal/snapshot"
	"github.com/bryanlundberg/wcadata/internal/web"
)

// cmd/deploy sets it at build time.
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var err error
	if len(os.Args) > 1 && os.Args[1] == "sync" {
		err = syncData(ctx, os.Args[2:])
	} else {
		err = serve(ctx, os.Args[1:])
	}
	if err != nil {
		log.Fatal(err)
	}
}

func serve(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("wcadata", flag.ExitOnError)
	addr := flags.String("addr", "localhost:8080", "listen address")
	dir := flags.String("data", "data", "directory for exports and snapshots")
	site := flags.String("url", "", "public address of the site (default: http:// and the listen address)")
	flags.Parse(args)
	if flags.NArg() > 0 {
		return fmt.Errorf("unknown command %q", flags.Arg(0))
	}

	data, err := openNewest(*dir)
	if err != nil {
		return err
	}
	defer data.Close()
	if version == "dev" {
		// Each run may be a different build, so browsers must not reuse pages.
		version += time.Now().Format("-150405")
	}
	operator := web.Operator{
		Name:         os.Getenv("WCADATA_OPERATOR"),
		PrivacyEmail: os.Getenv("WCADATA_PRIVACY_EMAIL"),
		Country:      os.Getenv("WCADATA_OPERATOR_COUNTRY"),
	}
	handler, err := web.NewWithOperator(data, version, cmp.Or(*site, "http://"+*addr), operator)
	if err != nil {
		return err
	}
	// Rendering every page at startup leaves far more garbage than the
	// handler keeps; give it back to the system instead of holding the peak.
	debug.FreeOSMemory()
	// The handler is ready before the port opens, so no request waits for it.
	listener, err := listen(*addr)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    32 << 10,
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(listener) }()
	log.Printf("version %s with data of %s listening on http://%s", version, data.ExportDate.Format(time.DateOnly), *addr)
	if err := notifyReady(); err != nil {
		log.Printf("tell systemd the server is ready: %v", err)
	}

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	// Requests end before the deferred Close takes the data away.
	shutdown, cancel := context.WithTimeout(context.Background(), srv.WriteTimeout+time.Second)
	defer cancel()
	return srv.Shutdown(shutdown)
}

// notifyReady implements the readiness message of systemd's sd_notify protocol.
func notifyReady() error {
	socket := os.Getenv("NOTIFY_SOCKET")
	if socket == "" {
		return nil
	}
	conn, err := net.DialUnix("unixgram", nil, &net.UnixAddr{Name: socket, Net: "unixgram"})
	if err != nil {
		return err
	}
	defer conn.Close()
	_, err = conn.Write([]byte("READY=1"))
	return err
}

func openNewest(dir string) (*snapshot.Snapshot, error) {
	// Names are UTC dates, and Glob sorts them.
	paths, err := filepath.Glob(snapshot.Path(dir, "*"))
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, errors.New(`no data: run "wcadata sync" first`)
	}
	return snapshot.Open(paths[len(paths)-1])
}
