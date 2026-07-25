all: Setup Downloads Generate

update:
	go get -v -u ./...

# Reports whether the committed client and SDE types have fallen behind
# upstream. Downloads only two small JSON documents; exits 1 on drift.
check:
	go run scripts/check.go

Setup:
	go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@latest
	go mod tidy
ESI_COMPAT_DATE ?= $(shell curl -sSL https://esi.evetech.net/meta/compatibility-dates | \
	sed -n 's/.*"compatibility_dates": *\[[^"]*"\([0-9-]*\)".*/\1/p')

Downloads:
	@echo "using ESI compatibility date: $(ESI_COMPAT_DATE)"
	curl -sSL -H "X-Compatibility-Date: $(ESI_COMPAT_DATE)" \
		https://esi.evetech.net/meta/openapi.json -o openapi.json
	rm -rf models esi/esi.gen.go esi/compat.gen.go
	mkdir -p esi
	go run scripts/normalize.go openapi.json esi-openapi.json esi/compat.gen.go
GOBIN := $(shell go env GOBIN)
ifeq ($(GOBIN),)
GOBIN := $(shell go env GOPATH)/bin
endif

Generate:
	$(GOBIN)/oapi-codegen -generate types,client -package esi -o esi/esi.gen.go esi-openapi.json
	go run scripts/generator.go scripts/sde.go
	go mod tidy

#cat .\swagger.json | jq -r '[.paths | to_entries | .[].value | to_entries | .[].value.tags[0]] | sort | unique | join(\", \")'
