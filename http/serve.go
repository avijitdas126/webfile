package serve


import (
	"fmt"
	"html"
	"log"
	"net/http"
	"sync"
	"github.com/avijitdas126/webfile/client"
)

type countHandler struct {
	mu sync.Mutex // guards n
	n  int
}

func (h *countHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.n++
	fmt.Fprintf(w, "count is %d\n", h.n)
}

func Run() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(client.DistDirFS))))
	http.Handle("/",new(countHandler))
	http.HandleFunc("/count", func(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, %q", html.EscapeString(r.URL.Path))
})
	log.Fatal(http.ListenAndServe(":8080", nil))
}
