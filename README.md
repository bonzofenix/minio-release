# minio-release

BOSH release for an S3-compatible object store (ex: MinIO, now Silo)
Used as:
- blobstore for buildpacks
- droplets
- packages 
- resources

## Why Silo instead of upstream MinIO

Upstream MinIO community edition is archived and unmaintained, no cluster option

- `github.com/minio/minio` is archived
- last release: `RELEASE.2025-10-15T17-29-55Z`

This release ships [PGSTY Silo](https://github.com/pgsty/silo), a maintained fork of the MinIO server
- receives security backports.




## Testing

```sh
./test/smoke.sh   # requires a deployed `minio` deployment
```
