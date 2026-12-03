// test-app runs on Cloud Foundry and proves an app can use MinIO over S3.
// GET / creates a bucket, puts an object, reads it back, deletes both, and
// returns 200 "put/get/delete ok". Any failed step returns 502 with the step.
package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

const (
	successMessage = "put/get/delete ok"
	requestTimeout = 20 * time.Second
	objectKey      = "hello.txt"
)

func main() {
	endpoint, err := url.Parse(requiredEnv("MINIO_URL"))
	if err != nil {
		log.Fatalf("bad MINIO_URL: %v", err)
	}
	client := newMinioClient(endpoint)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), requestTimeout)
		defer cancel()
		if step, err := roundTrip(ctx, client); err != nil {
			http.Error(w, fmt.Sprintf("%s failed: %v", step, err), http.StatusBadGateway)
			return
		}
		fmt.Fprintln(w, successMessage)
	})

	port := envOrDefault("PORT", "8080")
	log.Printf("listening on :%s, minio at %s", port, endpoint.Host)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func newMinioClient(endpoint *url.URL) *minio.Client {
	client, err := minio.New(endpoint.Host, &minio.Options{
		Creds:  credentials.NewStaticV4(requiredEnv("MINIO_ACCESS_KEY"), requiredEnv("MINIO_SECRET_KEY"), ""),
		Secure: endpoint.Scheme == "https",
	})
	if err != nil {
		log.Fatalf("minio client: %v", err)
	}
	return client
}

// roundTrip runs one put/get/delete cycle in a throwaway bucket and returns
// the name of the step that failed.
func roundTrip(ctx context.Context, c *minio.Client) (string, error) {
	bucket := fmt.Sprintf("smoke-%d", time.Now().UnixNano())
	payload := []byte("hello from cf " + bucket)

	if err := c.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
		return "make-bucket", err
	}
	// Fresh context so cleanup still runs after a timeout.
	defer c.RemoveBucket(context.Background(), bucket)

	if _, err := c.PutObject(ctx, bucket, objectKey, bytes.NewReader(payload), int64(len(payload)), minio.PutObjectOptions{}); err != nil {
		return "put", err
	}
	obj, err := c.GetObject(ctx, bucket, objectKey, minio.GetObjectOptions{})
	if err != nil {
		return "get", err
	}
	got, err := io.ReadAll(obj)
	obj.Close()
	if err != nil {
		return "get", err
	}
	if !bytes.Equal(got, payload) {
		return "compare", fmt.Errorf("got %q, want %q", got, payload)
	}
	if err := c.RemoveObject(ctx, bucket, objectKey, minio.RemoveObjectOptions{}); err != nil {
		return "delete", err
	}
	return "", nil
}

func requiredEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("%s is required", key)
	}
	return value
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
