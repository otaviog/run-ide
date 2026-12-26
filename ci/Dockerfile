# run-ide CI image: the pinned toolchain the CI gate uses, so the gate is
# identical on the home server and on GitHub-hosted runners.
#
# The base tracks the Go line declared in go.mod; the linter is pinned to the
# exact version the workflows used, so an image run and a local run never
# disagree on which toolchain produced a pass or a fail.
ARG GO_VERSION=1.26
FROM golang:${GO_VERSION}

ARG GOLANGCI_LINT_VERSION=2.16.0
# TARGETARCH is a predefined BuildKit arg (amd64/arm64); it matches the
# golangci-lint release asset naming.
ARG TARGETARCH
RUN set -eux; \
    curl -sSfL -o /tmp/gcl.tar.gz \
      "https://github.com/golangci/golangci-lint/releases/download/v${GOLANGCI_LINT_VERSION}/golangci-lint-${GOLANGCI_LINT_VERSION}-linux-${TARGETARCH}.tar.gz"; \
    tar -xzf /tmp/gcl.tar.gz -C /tmp; \
    install -m 0755 "$(find /tmp -name golangci-lint -type f | head -1)" /usr/local/bin/golangci-lint; \
    rm -f /tmp/gcl.tar.gz; \
    golangci-lint --version; \
    go version