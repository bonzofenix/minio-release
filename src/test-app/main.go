// test-app checks a MinIO cluster from inside Cloud Foundry: GET / writes an
// object through the first node and reads it back through every node.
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
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

const objectKey = "hello.txt"

func main() {
	cluster := clusterFromEnv()
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()
		if err := runSmokeTest(ctx, cluster); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		fmt.Fprintln(w, "put/get/delete ok")
	})
	log.Fatal(http.ListenAndServe(":"+listenPort(), nil))
}

// cluster is every MinIO node, each reached directly.
type cluster []*minio.Client

func (c cluster) writer() *minio.Client { return c[0] }

func clusterFromEnv() cluster {
	creds := credentials.NewStaticV4(mustEnv("MINIO_ACCESS_KEY"), mustEnv("MINIO_SECRET_KEY"), "")
	var nodes cluster
	for _, raw := range strings.Split(mustEnv("MINIO_URLS"), ",") {
		nodes = append(nodes, connect(raw, creds))
	}
	return nodes
}

func connect(rawURL string, creds *credentials.Credentials) *minio.Client {
	u, err := url.Parse(rawURL)
	if err != nil {
		log.Fatalf("bad minio url %q: %v", rawURL, err)
	}
	client, err := minio.New(u.Host, &minio.Options{Creds: creds, Secure: u.Scheme == "https"})
	if err != nil {
		log.Fatalf("minio client %s: %v", u.Host, err)
	}
	return client
}

// runSmokeTest writes a fresh object, checks every node can read it back,
// then removes it again.
func runSmokeTest(ctx context.Context, nodes cluster) error {
	bucket := fmt.Sprintf("smoke-%d", time.Now().UnixNano())
	payload := []byte("hello from cf " + bucket)

	if err := write(ctx, nodes.writer(), bucket, payload); err != nil {
		return err
	}
	defer cleanUp(nodes.writer(), bucket)

	return verifyEveryNodeReads(ctx, nodes, bucket, payload)
}

func write(ctx context.Context, node *minio.Client, bucket string, payload []byte) error {
	if err := node.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
		return nodeError("make-bucket", node, err)
	}
	if _, err := node.PutObject(ctx, bucket, objectKey, bytes.NewReader(payload), int64(len(payload)), minio.PutObjectOptions{}); err != nil {
		cleanUp(node, bucket)
		return nodeError("put", node, err)
	}
	return nil
}

func verifyEveryNodeReads(ctx context.Context, nodes cluster, bucket string, want []byte) error {
	for _, node := range nodes {
		got, err := read(ctx, node, bucket)
		if err != nil {
			return nodeError("get", node, err)
		}
		if !bytes.Equal(got, want) {
			return nodeError("get", node, fmt.Errorf("got %q, want %q", got, want))
		}
	}
	return nil
}

func read(ctx context.Context, node *minio.Client, bucket string) ([]byte, error) {
	obj, err := node.GetObject(ctx, bucket, objectKey, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer obj.Close()
	return io.ReadAll(obj)
}

// cleanUp uses its own context so it still runs after the request timed out.
// Failures are only logged: the check result matters more than leftovers.
func cleanUp(node *minio.Client, bucket string) {
	ctx := context.Background()
	if err := node.RemoveObject(ctx, bucket, objectKey, minio.RemoveObjectOptions{}); err != nil {
		log.Printf("cleanup: remove %s/%s: %v", bucket, objectKey, err)
	}
	if err := node.RemoveBucket(ctx, bucket); err != nil {
		log.Printf("cleanup: remove bucket %s: %v", bucket, err)
	}
}

func nodeError(step string, node *minio.Client, err error) error {
	return fmt.Errorf("%s via %s: %w", step, node.EndpointURL().Host, err)
}

func listenPort() string {
	if port := os.Getenv("PORT"); port != "" {
		return port
	}
	return "8080"
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		log.Fatalf("%s is required", key)
	}
	return v
}
