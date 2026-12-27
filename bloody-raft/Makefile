# Local test targets for the bloody-raft library port. Unlike the other
# products in this repo (braft/, openraft/, aeron/, camunda/), bloody-raft
# is a core library with no deployable server, so there is nothing to push
# to the AWS fleet -- these targets run its Blood test suite on this
# machine instead.
#
# First time only: `make setup` installs the pinned Blood 0.0.22 toolchain
# into ~/.blood and fetches the pinned etcd/raft reference checkout that
# most tests use as fixtures. Both steps are idempotent.

# setup.sh installs the toolchain into ~/.blood/bin, which is not
# necessarily on PATH in the shell that runs make.
BLOOD ?= $(if $(wildcard $(HOME)/.blood/bin/blood),$(HOME)/.blood/bin/blood,blood)

.PHONY: setup reference test check lint

## Install the pinned Blood toolchain and fetch the reference fixtures
setup:
	bash scripts/init.sh

## Fetch/verify the pinned etcd/raft reference checkout (test fixtures)
reference:
	bash reference/fetch.sh

## Run the full Blood test suite
test: reference
	$(BLOOD) test

## Compiler checks
check:
	$(BLOOD) check

## Linter
lint:
	$(BLOOD) lint
