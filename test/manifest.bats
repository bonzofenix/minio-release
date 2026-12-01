#!/usr/bin/env bats

@test "manifest interpolates" {
  run bosh int manifest/minio.yml -l vars/local.yml
  [ "$status" -eq 0 ]
}
