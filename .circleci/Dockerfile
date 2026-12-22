# check=skip=InvalidDefaultArgInFrom
# Copyright 2026 The Agent Substrate Authors
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# Fork (giantswarm/substrate): the image of one component of the Giant Swarm
# line, built by the architect orb's push-to-registries job for linux/amd64 and
# linux/arm64 (FORK.md, "Publishing"). It reproduces what ko builds for
# upstream: the binary of ./cmd/<component>, compiled with CGO_ENABLED=0 and
# -trimpath from the vendored modules (the VCS revision embedded from the
# checkout, as ko does), at /ko-app/<component> on the distroless base
# .ko.yaml pins, /ko-app on PATH and the binary as the ENTRYPOINT. The builder
# runs on the build host's own architecture and cross-compiles — nothing is
# emulated; the runtime stage only copies. An ENTRYPOINT in exec form cannot
# take a build argument, so the last FROM selects one of the runtime
# stages by COMPONENT — which has no default on purpose: a build without it
# fails instead of quietly producing some component (the directive on the
# first line stops the linter from asking for one).
#
#   docker build --build-arg COMPONENT=ateapi -f .circleci/Dockerfile .

ARG COMPONENT

FROM --platform=$BUILDPLATFORM golang:1.27 AS builder
ARG COMPONENT
# The package path under cmd/ when it differs from the binary's name.
ARG COMPONENT_PATH=""
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -mod=vendor -o /ko-app/${COMPONENT} ./cmd/${COMPONENT_PATH:-${COMPONENT}}

FROM gcr.io/distroless/static-debian13:nonroot@sha256:18f4cc26c9ffa7f20a359298be7deadac5c607c8e03a02b8119f1a5fc2f82c99 AS runtime
ARG COMPONENT
COPY --from=builder /ko-app/${COMPONENT} /ko-app/${COMPONENT}
ENV PATH=$PATH:/ko-app

FROM runtime AS ateapi
ENTRYPOINT ["/ko-app/ateapi"]

FROM runtime AS atecontroller
ENTRYPOINT ["/ko-app/atecontroller"]

# atelet runs the node's kubelet credential providers, which some platforms
# ship dynamically linked: it takes the glibc base, as .ko.yaml says.
FROM gcr.io/distroless/base-debian13:latest@sha256:923cd61432dc06a56a66d41059814c462411d341c2e5aec92f3f281667a6dd69 AS atelet
COPY --from=builder /ko-app/atelet /ko-app/atelet
ENV PATH=$PATH:/ko-app
ENTRYPOINT ["/ko-app/atelet"]

FROM runtime AS atenet
ENTRYPOINT ["/ko-app/atenet"]

FROM runtime AS podcertcontroller
ENTRYPOINT ["/ko-app/podcertcontroller"]

FROM runtime AS ateworker-gvisor
# The worker reads its runsc flags from KO_DATA_PATH, as ko lays it out.
COPY cmd/ateworker-gvisor/kodata /var/run/ko
ENV KO_DATA_PATH=/var/run/ko
ENTRYPOINT ["/ko-app/ateworker-gvisor"]

FROM runtime AS ateworker-microvm
ENTRYPOINT ["/ko-app/ateworker-microvm"]

FROM runtime AS objectstore-plugin
ENTRYPOINT ["/ko-app/objectstore-plugin"]

FROM runtime AS kubernetes-secrets
ENTRYPOINT ["/ko-app/kubernetes-secrets"]

FROM runtime AS ate-idp-server
ENTRYPOINT ["/ko-app/ate-idp-server"]

# ate-convert, the one-time 1.x to 2.0 conversion (docs/guides/upgrade.md),
# with what its snapshot step drives: ateworker-gvisor built with the
# ateconvert tag, the worker's runsc flags and the runsc of the default
# SandboxConfig version (charts/substrate/templates/sandboxconfig-gvisor.yaml,
# its asset for the target architecture, checked against its sha256).
FROM --platform=$BUILDPLATFORM golang:1.27 AS ate-convert-builder
ARG TARGETOS
ARG TARGETARCH
ARG GVISOR_RELEASE=20261102.0
ARG GVISOR_SHA256_AMD64=a1439ffbba7d212e0fde32ea79fa9bb51cbc4c5f6c16af1f047260290b861d42
ARG GVISOR_SHA256_ARM64=f702ae92ad7a0c4134be34ca23f52966dbb696db0c0f5b8ec439210ab2cd7c6a
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -mod=vendor -o /out/ate-convert ./cmd/ate-convert && \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -mod=vendor -tags ateconvert -o /out/ateworker-gvisor ./cmd/ateworker-gvisor && \
    case "$TARGETARCH" in \
      amd64) arch=x86_64; sum=$GVISOR_SHA256_AMD64 ;; \
      arm64) arch=aarch64; sum=$GVISOR_SHA256_ARM64 ;; \
      *) echo "no gVisor asset for $TARGETARCH" >&2; exit 1 ;; \
    esac && \
    apt-get update -qq && apt-get install -y -qq zstd >/dev/null && \
    curl -fsSL -o /tmp/gvisor.tar.zstd "https://storage.googleapis.com/gvisor/releases/release/${GVISOR_RELEASE}/${arch}/gvisor.tar.zstd" && \
    echo "$sum  /tmp/gvisor.tar.zstd" | sha256sum -c - && \
    mkdir -p /out/gvisor && tar --zstd -xf /tmp/gvisor.tar.zstd -C /out/gvisor && \
    cp cmd/ateworker-gvisor/kodata/internal_flags.json /out/internal_flags.json

FROM gcr.io/distroless/base-debian13:latest@sha256:923cd61432dc06a56a66d41059814c462411d341c2e5aec92f3f281667a6dd69 AS ate-convert
COPY --from=ate-convert-builder /out/ /opt/ate-convert/
ENV PATH=$PATH:/opt/ate-convert
ENTRYPOINT ["/opt/ate-convert/ate-convert"]

FROM ${COMPONENT}
