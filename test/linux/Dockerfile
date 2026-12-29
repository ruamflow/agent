# An Ubuntu desktop's print and scan systems, for test/linux/run.sh.
FROM golang:1.27-bookworm AS go
FROM ubuntu:24.04
RUN apt-get update -qq && DEBIAN_FRONTEND=noninteractive apt-get install -y -qq --no-install-recommends \
  ca-certificates curl gcc libc6-dev pkg-config libpcsclite-dev \
  cups cups-client cups-filters ghostscript poppler-utils sane-utils libsane1 \
  dbus python3-dbus python3-gi >/dev/null
COPY --from=go /usr/local/go /usr/local/go
ENV PATH=/usr/local/go/bin:$PATH
