#!/bin/bash
set -eu
bosh -d minio ssh minio-server/0 -c 'curl -sf http://127.0.0.1:9000/minio/health/live' && echo PASS
