#!/bin/bash
# The Mac half of the MyGo 1.0 trial's checks: 0.x main, beta.4, the lane.
out=/tmp/mygo-mac/out; mkdir -p $out
tree() { case $1 in zerox) echo /tmp/mygo-mac/zerox;; beta4) echo /tmp/mygo-mac/beta4;; lane) echo /Users/nate-mona/code/mygo/.lane/trees/mygo-v1-trial;; esac; }
step() { tag=$1 name=$2; shift 2; s=$(date +%s); if bash -c "$*" > $out/$tag-$name.log 2>&1; then r=PASS; else r="FAIL($?)"; fi; echo "$tag $name $r $(( $(date +%s)-s ))s" >> $out/summary.txt; }
CCIOS="$(xcrun --sdk iphoneos --find clang) -isysroot $(xcrun --sdk iphoneos --show-sdk-path) -arch arm64"
for tag in zerox beta4 lane; do
  cd "$(tree $tag)"
  step $tag ios-vet "GOOS=ios GOARCH=arm64 CGO_ENABLED=1 CC='$CCIOS' go vet ./..."
  step $tag test "go test -timeout 30m ./..."
done
for tag in zerox lane; do
  cd "$(tree $tag)"
  for app in counter-native hello; do
    go build -trimpath -tags mygo_noinspector -ldflags "-s -w -X github.com/egoist/mygo.production=1" -o /tmp/mygo-mac/$tag-$app ./examples/$app && echo "$tag $app $(stat -f %z /tmp/mygo-mac/$tag-$app)" >> $out/sizes.txt || echo "$tag $app BUILD-FAIL" >> $out/sizes.txt
  done
done
for tag in zerox beta4 lane; do
  cd "$(tree $tag)"
  step $tag e2e "MYGO_E2E=1 go test -v -timeout 90m ./internal/e2e"
done
echo ALL-DONE >> $out/summary.txt
