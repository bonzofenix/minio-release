# minio-release

BOSH release for a MinIO-compatible S3 object store

## Why Silo instead of upstream MinIO

The MinIO community edition is archived, so it gets no more security fixes.
This release ships [PGSTY Silo](https://github.com/pgsty/silo), a maintained
fork of the MinIO server. Same binary interface, same S3 API.

## Jobs

- `minio-server`: one MinIO node per instance. All instances form one
  cluster; each node finds its peers through its own `minio` link. A
  `post-start` script waits until the node is live before bosh moves on.
- `smoke-tests` (errand): pushes `test-app` to CF. The app writes an object
  through one node and reads it back through every node.

## Deploy

```sh
make deploy            # build + upload a dev release, then deploy
make run-smoke-tests   # run the errand (needs CF on the same network)
make unit              # offline job template tests
```

`manifest/minio.yml` needs the vars in `vars/local.yml`. Ops files:

- `manifest/ops/bosh-lite.yml`: Docker CPI only. Docker puts persistent
  disks on the root filesystem, which MinIO refuses unless
  `allow_root_drive` is set.
- `manifest/ops/cf-smoke-tests.yml`: adds the smoke-tests errand.
