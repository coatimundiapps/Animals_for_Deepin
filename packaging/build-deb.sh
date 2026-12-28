#!/bin/sh
# Build the Deepin .deb package. Run from anywhere; needs Go and dpkg-deb.
# Example: PATH=/tmp/gotool/go/bin:$PATH sh packaging/build-deb.sh
set -eu
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"
VERSION="${VERSION:-$(sed -n 's/^const version = "\(.*\)"/\1/p' cmd/catcursor/main.go)}"
ARCH=amd64
GO="${GO:-go}"

GOOS=linux GOARCH="$ARCH" CGO_ENABLED=0 "$GO" run ./cmd/assets
GOOS=linux GOARCH="$ARCH" CGO_ENABLED=0 "$GO" build -buildvcs=false -trimpath \
    -ldflags "-s -w" -o out/deb/animals-cursor ./cmd/catcursor

stage="dist/deb/animals-cursor-deepin_${VERSION}_${ARCH}"
rm -rf "$stage"
mkdir -p "$stage/DEBIAN" "$stage/usr/bin" \
    "$stage/usr/share/animals-cursor/settings/icons" \
    "$stage/usr/share/applications" \
    "$stage/etc/xdg/autostart" \
    "$stage/usr/share/doc/animals-cursor-deepin"
install -m 755 out/deb/animals-cursor "$stage/usr/bin/animals-cursor"
install -m 755 settings/settings_qt.py "$stage/usr/share/animals-cursor/settings/settings_qt.py"
cp out/Settings/*.png "$stage/usr/share/animals-cursor/settings/icons/"
# Install every hicolor icon size from assets/hicolor.
for icon in assets/hicolor/*/apps/animals-cursor.png; do
    size="$(basename "$(dirname "$(dirname "$icon")")")"
    dest="$stage/usr/share/icons/hicolor/$size/apps"
    mkdir -p "$dest"
    install -m 644 "$icon" "$dest/animals-cursor.png"
done
install -m 644 packaging/deepin/animals-cursor.desktop \
    "$stage/usr/share/applications/animals-cursor.desktop"
install -m 644 packaging/deepin/animals-cursor-autostart.desktop \
    "$stage/etc/xdg/autostart/animals-cursor.desktop"
mkdir -p "$stage/usr/lib/udev/rules.d"
install -m 644 packaging/deepin/70-animals-cursor-input.rules \
    "$stage/usr/lib/udev/rules.d/70-animals-cursor-input.rules"
install -m 644 CHANGELOG.md "$stage/usr/share/doc/animals-cursor-deepin/changelog.md"
sed "s/@VERSION@/${VERSION}/" packaging/deepin/control > "$stage/DEBIAN/control"
install -m 755 packaging/deepin/postinst "$stage/DEBIAN/postinst"

mkdir -p dist
rm -f "dist/animals-cursor-deepin_${VERSION}_${ARCH}.deb"
dpkg-deb --root-owner-group --build "$stage" \
    "dist/animals-cursor-deepin_${VERSION}_${ARCH}.deb"
echo "Built dist/animals-cursor-deepin_${VERSION}_${ARCH}.deb"
