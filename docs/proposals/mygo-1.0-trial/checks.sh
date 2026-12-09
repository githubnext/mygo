#!/bin/bash
# usage: checks.sh <tree> <outdir>
set -u
tree=$1; out=$2; mkdir -p "$out"; cd "$tree" || exit 1
export PATH=$HOME/.local/go/bin:$HOME/go/bin:$HOME/.bun/bin:$PATH
sum="$out/summary.txt"; : > "$sum"
step() { name=$1; shift; s=$(date +%s); if bash -c "$*" > "$out/$name.log" 2>&1; then r=PASS; else r="FAIL($?)"; fi; echo "$name $r $(( $(date +%s)-s ))s" >> "$sum"; }
step build-linux   'go build ./...'
step build-darwin  'GOOS=darwin CGO_ENABLED=0 go build ./...'
step build-windows 'GOOS=windows go build ./...'
step vet-linux     'go vet ./...'
step vet-darwin    'GOOS=darwin CGO_ENABLED=0 go vet ./...'
step vet-windows   'GOOS=windows go vet ./...'
step vet-noinspector 'go vet -tags mygo_noinspector ./...'
step vet-wasm      'GOOS=js GOARCH=wasm go vet $(GOOS=js GOARCH=wasm go list ./... | grep -v /cmd/mygo)'
step test          'go test ./... 2>&1'
step e2e-build     'go test -c -o '"$out"'/e2e.test ./internal/e2e'
step e2e           'cd '"$out"' && rm -rf /tmp/mygo-xdg-$$ && MYGO_E2E=1 XDG_DATA_HOME=/tmp/mygo-xdg-$$/data XDG_CONFIG_HOME=/tmp/mygo-xdg-$$/config timeout 3600 xvfb-run -a -s "-screen 0 1920x1080x24" dbus-run-session -- ./e2e.test -test.v -test.timeout 55m'
echo DONE >> "$sum"
