.PHONY: unit smoke deploy

unit:
	bats test/manifest.bats

smoke:
	bats test/smoke.bats

deploy:
	bosh create-release --force && bosh upload-release && bosh -d minio deploy manifest/minio.yml -l vars/local.yml
