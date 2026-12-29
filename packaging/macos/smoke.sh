#!/bin/bash
# Installs, uses and removes the agent on a throwaway Mac such as a CI runner.
set -uo pipefail
exe="$HOME/Applications/RuamFlow Agent.app/Contents/MacOS/ruamflow-agent"
data="$HOME/Library/Application Support/RuamFlow Agent"
agent="$HOME/Library/LaunchAgents/com.ruamflow.agent.plist"
check() { if "${@:2}"; then echo "ok   $1"; else echo "FAIL $1"; cat "$data"/log/*.log; exit 1; fi; }
healthy() {
  for _ in $(seq 60); do
    port=$(plutil -extract port raw "$data/running.json" 2>/dev/null)
    curl -fs -H 'Origin: https://a.example' "http://127.0.0.1:$port/v1/health" >/dev/null && return
    sleep 0.25
  done
  return 1
}
gone() { ! pgrep -f "$exe" >/dev/null; }
installer -pkg "$1" -target CurrentUserHomeDirectory >/dev/null
check "installed in the user's own folder, without sudo" test -x "$exe"
check "the agent answers after installing" healthy
check "starts at sign-in" test -f "$agent"
installer -pkg "$1" -target CurrentUserHomeDirectory >/dev/null
check "an update over a running agent" healthy
"$exe" quit
check "quit leaves no process" gone
