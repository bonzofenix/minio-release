OPS ?= -o manifest/ops/cf-smoke-tests.yml -o manifest/ops/bosh-lite.yml

.DEFAULT_GOAL := help
.PHONY: help unit smoke deploy run-smoke-tests vendor

help: ## List targets
	@grep -E '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-16s %s\n", $$1, $$2}'

unit: ## Offline manifest checks (bats)
	bats test/manifest.bats

smoke: ## Smoke tests against the deployed minio (bats, includes the errand)
	bats test/smoke.bats

deploy: vendor ## Build + upload dev release, deploy minio with the smoke-tests errand
	bosh create-release --force && bosh upload-release && bosh -n -d minio deploy manifest/minio.yml -l vars/local.yml $(OPS)

run-smoke-tests: ## Run only the smoke-tests errand (pushes test-app to CF)
	bosh -d minio run-errand smoke-tests

vendor: ## Vendor Go deps into src/ (bosh compiles offline from these)
	cd src/test-app && go mod vendor
