// test-app runs on Cloud Foundry and checks it can reach MinIO.
// GET / returns 200 "minio ok" when MinIO's liveness endpoint answers 200.
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	minioURL := os.Getenv("MINIO_URL")
	if minioURL == "" {
		log.Fatal("MINIO_URL is required")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	client := &http.Client{Timeout: 5 * time.Second}
	http.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		resp, err := client.Get(minioURL + "/minio/health/live")
		if err != nil {
			http.Error(w, "minio unreachable: "+err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			http.Error(w, fmt.Sprintf("minio unhealthy: %d", resp.StatusCode), http.StatusBadGateway)
			return
		}
		fmt.Fprintln(w, "minio ok")
	})

	log.Printf("listening on :%s, minio at %s", port, minioURL)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
