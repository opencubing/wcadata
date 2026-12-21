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
	"sync/atomic"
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

	if version == "dev" {
		// Each run may be a different build, so browsers must not reuse pages.
		version += time.Now().Format("-150405")
	}
	operator := web.Operator{
		Name:         os.Getenv("WCADATA_OPERATOR"),
		PrivacyEmail: os.Getenv("WCADATA_PRIVACY_EMAIL"),
		Country:      os.Getenv("WCADATA_OPERATOR_COUNTRY"),
	}
	load := func(path string) (*loaded, error) {
		data, err := snapshot.Open(path)
		if err != nil {
			return nil, err
		}
		handler, err := web.NewWithOperator(data, version, cmp.Or(*site, "http://"+*addr), operator)
		if err != nil {
			data.Close()
			return nil, err
		}
		// Rendering every page leaves far more garbage than the handler
		// keeps; give it back to the system instead of holding the peak.
		debug.FreeOSMemory()
		return &loaded{path, data, handler}, nil
	}
	path, err := newestSnapshot(*dir)
	if err != nil {
		return err
	}
	current, err := load(path)
	if err != nil {
		return err
	}
	defer func() { current.data.Close() }()
	var active atomic.Pointer[http.Handler]
	active.Store(&current.handler)

	// The handler is ready before the port opens, so no request waits for it.
	listener, err := listen(*addr)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			(*active.Load()).ServeHTTP(w, r)
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    32 << 10,
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(listener) }()
	log.Printf("version %s with data of %s listening on http://%s", version, current.data.ExportDate.Format(time.DateOnly), *addr)
	if err := notifyReady(); err != nil {
		log.Printf("tell systemd the server is ready: %v", err)
	}

	// systemd sends SIGHUP after "wcadata sync" writes a new snapshot.
	reload := make(chan os.Signal, 1)
	signal.Notify(reload, syscall.SIGHUP)
	reloaded := make(chan *loaded, 1)
	reloading := false
	for {
		select {
		case err := <-failed:
			return err
		case <-reload:
			path, err := newestSnapshot(*dir)
			if reloading || err == nil && path == current.path {
				continue
			}
			reloading = true
			go func() {
				next, err := load(path)
				if err != nil {
					log.Printf("keep the data of %s: %v", current.data.ExportDate.Format(time.DateOnly), err)
				}
				reloaded <- next
			}()
		case next := <-reloaded:
			reloading = false
			if next == nil {
				continue
			}
			active.Store(&next.handler)
			previous := current.data
			current = next
			// Requests still using the previous data end within their write timeout.
			time.AfterFunc(time.Minute, func() {
				previous.Close()
				debug.FreeOSMemory()
			})
			log.Printf("now serving data of %s", current.data.ExportDate.Format(time.DateOnly))
		case <-ctx.Done():
			// Requests end before the deferred Close takes the data away.
			shutdown, cancel := context.WithTimeout(context.Background(), srv.WriteTimeout+time.Second)
			defer cancel()
			return srv.Shutdown(shutdown)
		}
	}
}

// loaded is the data being served and the handler built from it.
type loaded struct {
	path    string
	data    *snapshot.Snapshot
	handler http.Handler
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

func newestSnapshot(dir string) (string, error) {
	// Names are UTC dates, and Glob sorts them.
	paths, err := filepath.Glob(snapshot.Path(dir, "*"))
	if err != nil {
		return "", err
	}
	if len(paths) == 0 {
		return "", errors.New(`no data: run "wcadata sync" first`)
	}
	return paths[len(paths)-1], nil
}
