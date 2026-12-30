#!/bin/bash
# Runs inside the image from this folder: real CUPS with a real label driver,
# SANE's test scanner, and the tray menu over D-Bus.
set -euo pipefail
cd "$(dirname "$0")/../.."
echo test > /etc/sane.d/dll.conf; rm -f /etc/sane.d/dll.d/*
mkdir -p /run/cups && cupsd
for _ in $(seq 50); do lpstat -r >/dev/null 2>&1 && break; sleep 0.1; done
# The tests listen on these ports, the way a network printer does.
printer() { lpadmin -p "$1" -E -v "socket://127.0.0.1:$2" -m "$3" 2>/dev/null; }
printer Label 9101 drv:///sample.drv/zebra.ppd
printer Laser 9102 lsb/usr/cupsfilters/Generic-PDF_Printer-PDF.ppd
lpadmin -d Laser
export RUAMFLOW_TEST_LINUX=1 GOFLAGS=-buildvcs=false
unformatted=$(gofmt -l .); test -z "$unformatted" || { echo "FAIL gofmt: $unformatted"; exit 1; }
go vet ./...
go test -timeout 90s ./...
go build -o /tmp/ruamflow-agent ./cmd/ruamflow-agent
dbus-run-session -- python3 -B test/linux/tray.py /tmp/ruamflow-agent
dbus-run-session -- python3 -B test/linux/trouble.py /tmp/ruamflow-agent
