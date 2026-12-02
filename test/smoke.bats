#!/usr/bin/env bats

# run a command on minio-server/0, return its stdout
remote() {
  bosh -d minio ssh minio-server/0 -r --json -c "$1" \
    | jq -r '.Tables[0].Rows[0].stdout' | tr -d '\r'
}

# HTTP status of a signed S3 ListBuckets call
s3_status() {
  remote "curl -s -o /dev/null -w '%{http_code}' --aws-sigv4 'aws:amz:us-east-1:s3' --user '$1:$2' http://127.0.0.1:9000/"
}

@test "minio is live" {
  run remote 'curl -s -o /dev/null -w "%{http_code}" http://127.0.0.1:9000/minio/health/live'
  [ "$output" = "200" ]
}

@test "default credentials are rejected" {
  run s3_status minioadmin minioadmin
  [ "$output" = "403" ]
}

@test "minio runs as a 4-drive erasure-coded cluster" {
  run remote 'sudo cat /var/vcap/store/minio-server/.minio.sys/format.json'
  [ "$status" -eq 0 ]
  [ "$(echo "$output" | jq -r .format)" = "xl" ]
  [ "$(echo "$output" | jq '.xl.sets | flatten | length')" -eq 4 ]
}
