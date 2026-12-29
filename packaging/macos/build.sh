#!/bin/bash
# Builds dist/ruamflow-agent-<version>.pkg for Apple and Intel chips.
# SIGN_APP and SIGN_PKG name Developer ID certificates; without them the package
# is unsigned and macOS asks the user to allow it.
set -euo pipefail
cd "$(dirname "$0")/../.."
version=$1; key=${2:-}
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
app="$work/root/RuamFlow Agent.app"
mkdir -p dist "$app/Contents/MacOS" "$app/Contents/Resources" "$work/icon.iconset"
for arch in arm64:arm64 amd64:x86_64; do
  CGO_ENABLED=1 GOARCH=${arch%:*} CC="clang -arch ${arch#*:}" MACOSX_DEPLOYMENT_TARGET=13.0 go build -trimpath \
    -ldflags "-s -w -X main.version=$version -X github.com/ruamflow/agent/internal/update.PublicKey=$key" \
    -o "$work/${arch%:*}" ./cmd/ruamflow-agent
done
lipo -create "$work/arm64" "$work/amd64" -output "$app/Contents/MacOS/ruamflow-agent"
sed "s/VERSION/$version/" packaging/macos/Info.plist > "$app/Contents/Info.plist"
for s in 16 32 128 256; do
  sips -z $s $s assets/icon.png --out "$work/icon.iconset/icon_${s}x$s.png" >/dev/null
  sips -z $((s * 2)) $((s * 2)) assets/icon.png --out "$work/icon.iconset/icon_${s}x$s@2x.png" >/dev/null
done
iconutil -c icns "$work/icon.iconset" -o "$app/Contents/Resources/icon.icns"
cp LICENSE "$app/Contents/Resources/LICENSE.txt"
go run ./tools/licences ./cmd/ruamflow-agent > "$app/Contents/Resources/THIRD_PARTY_LICENCES.txt"
if [ -n "${SIGN_APP:-}" ]; then codesign --force --options runtime --timestamp -s "$SIGN_APP" "$app"; else codesign --force -s - "$app"; fi
pkgbuild --analyze --root "$work/root" "$work/parts.plist" >/dev/null
plutil -replace 0.BundleIsRelocatable -bool NO "$work/parts.plist"
pkgbuild --quiet --root "$work/root" --component-plist "$work/parts.plist" --scripts packaging/macos/scripts \
  --identifier com.ruamflow.agent --version "$version" --install-location /Applications "$work/agent.pkg"
sed "s/VERSION/$version/" packaging/macos/distribution.xml > "$work/distribution.xml"
productbuild --quiet --distribution "$work/distribution.xml" --package-path "$work" ${SIGN_PKG:+--sign "$SIGN_PKG"} "dist/ruamflow-agent-$version.pkg"
echo "dist/ruamflow-agent-$version.pkg"
