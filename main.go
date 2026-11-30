package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"time"
)

func main() {
	// Receiver side: dump what the server sees.
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "remote_addr: %s\n", r.RemoteAddr)
		keys := make([]string, 0, len(r.Header))
		for k := range r.Header {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(w, "%s: %v\n", k, r.Header[k])
		}
	})

	// Sender side: fixed targets only, so this is not an open proxy.
	client := &http.Client{Timeout: 10 * time.Second}
	probe := func(url string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			if url == "" {
				http.Error(w, "target not configured", http.StatusNotImplemented)
				return
			}
			resp, err := client.Get(url)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadGateway)
				return
			}
			defer resp.Body.Close()
			fmt.Fprintf(w, "GET %s -> %s\n\n", url, resp.Status)
			io.Copy(w, resp.Body)
		}
	}
	http.HandleFunc("/probe/receiver", probe(os.Getenv("RECEIVER_URL")))
	http.HandleFunc("/probe/public", probe("https://ifconfig.me/ip"))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		panic(err)
	}
}
