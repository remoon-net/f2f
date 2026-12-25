#!/bin/sh
set -e

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
repo_root=$(dirname "$script_dir")
unit="$repo_root/packaging/systemd/we-local.service"
deb_dir="$repo_root/dist/linux-amd64"

if ! command -v dpkg-deb >/dev/null 2>&1; then
	echo "inject-deb-systemd: dpkg-deb is required" >&2
	exit 1
fi

deb=""
for candidate in "$deb_dir"/*.deb; do
	[ -f "$candidate" ] || continue
	if [ -z "$deb" ] || [ "$candidate" -nt "$deb" ]; then
		deb="$candidate"
	fi
done
if [ -z "$deb" ]; then
	echo "inject-deb-systemd: no .deb found in $deb_dir" >&2
	exit 1
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT INT TERM
root="$tmp/root"

dpkg-deb -R "$deb" "$root"
install -D -m 0644 "$unit" "$root/usr/lib/systemd/system/we-local.service"
install -m 0755 "$repo_root/packaging/deb/postinst" "$root/DEBIAN/postinst"
install -m 0755 "$repo_root/packaging/deb/postrm" "$root/DEBIAN/postrm"

if [ -f "$root/DEBIAN/md5sums" ]; then
	grep -v 'usr/lib/systemd/system/we-local.service$' "$root/DEBIAN/md5sums" > "$tmp/md5sums" || true
	mv "$tmp/md5sums" "$root/DEBIAN/md5sums"
fi
(
	cd "$root"
	md5sum usr/lib/systemd/system/we-local.service >> DEBIAN/md5sums
)

dpkg-deb --root-owner-group -b "$root" "$tmp/package.deb" >/dev/null
mv "$tmp/package.deb" "$deb"
echo "inject-deb-systemd: added we-local.service to $deb"
