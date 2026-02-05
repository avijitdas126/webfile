package serve

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os/signal"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/avijitdas126/webfile/client"
	"github.com/avijitdas126/webfile/logs"
	"github.com/avijitdas126/webfile/socket"
)

type healthchecker struct {
	mu sync.Mutex // guards n
	m  runtime.MemStats
}

func (h *healthchecker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
    logs.InfoLog.Println("200: ",r.URL)
	// Read memory statistics into the MemStats struct
	runtime.ReadMemStats(&h.m)

	// Display relevant metrics (values are in bytes)
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintf(w, "----Memory Usage----\n")
	fmt.Fprintf(w, "Allocated (HeapAlloc): %v MiB\n", h.m.HeapAlloc/1024/1024)
	fmt.Fprintf(w, "Total Allocations (TotalAlloc): %v MiB\n", h.m.TotalAlloc/1024/1024)
	fmt.Fprintf(w, "System (Sys): %v MiB\n", h.m.Sys/1024/1024)
	fmt.Fprintf(w, "Number of Goroutines: %v\n", runtime.NumGoroutine())

	time.Sleep(2 * time.Second)
	runtime.GC()
	fmt.Fprintf(w, "\nAfter manual GC:\n")
	runtime.ReadMemStats(&h.m)
	fmt.Fprintf(w, "Allocated (HeapAlloc): %v MiB\n", h.m.HeapAlloc/1024/1024)

}

func Execute() {
	logs.InfoLog.Println("Starting application at 8080")
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop() // Release resources associated with the context when main exits

	// Mux and server setup (replace with your actual handler)
	mux := http.NewServeMux()
	mux.Handle("/admin/", http.StripPrefix("/admin/", http.FileServer(http.FS(client.DistDirFS))))
	mux.Handle("/ping", new(healthchecker))
    mux.HandleFunc("/{path...}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		logs.ErrorLog.Printf("404: /%s not found", r.PathValue("path"))
		fmt.Fprintf(w, "404: /%s not found", r.PathValue("path"))
	})
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		socket.WsHandler(w,r)
	})
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
		// BaseContext can be used to propagate the global cancellation signal to all connections
		BaseContext: func(l net.Listener) context.Context {
			return ctx
		},
	}

	// 2. Run the server in a separate goroutine
	go func() {
		logs.InfoLog.Println("Server starting on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			// Error starting or listening
			logs.ErrorLog.Fatalf("Server error: %v", err)
		}
	}()

	// 3. Wait for the termination signal
	<-ctx.Done()
	logs.ErrorLog.Println("Received termination signal, starting graceful shutdown...")

	// Optional: Fail the readiness probe here in a real-world application (e.g., Kubernetes)
	// Give the load balancer time to update its endpoints
	time.Sleep(5 * time.Second)
	logs.ErrorLog.Println("Readiness check propagated, waiting for ongoing requests to finish.")

	// 4. Gracefully shut down the server with a timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		// Error from Shutdown: likely context timeout or other issue
		log.Printf("Server forced to shutdown: %v", err)
	} else {
		logs.ErrorLog.Println("Server stopped gracefully.")
	}

	// 5. Perform any final resource cleanup (e.g., close DB connections)
	logs.ErrorLog.Println("Resources released, application exiting.")

}
