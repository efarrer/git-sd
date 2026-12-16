#!/bin/sh
# Installs git-sd from a GitHub release.
#   curl -fsSL https://raw.githubusercontent.com/efarrer/git-sd/<tag>/install.sh | sh -s -- <tag>
# <tag> is a release such as v0.1.0; omit it for the latest release. Set
# INSTALL_DIR to change where it goes (default ~/.local/bin).
set -eu

repo=efarrer/git-sd
version=${1:-latest}
dir=${INSTALL_DIR:-$HOME/.local/bin}

case "$(uname -s)" in Linux) os=linux ;; Darwin) os=darwin ;; *) echo "unsupported OS: $(uname -s)" >&2; exit 1 ;; esac
case "$(uname -m)" in x86_64 | amd64) arch=amd64 ;; arm64 | aarch64) arch=arm64 ;; *) echo "unsupported architecture: $(uname -m)" >&2; exit 1 ;; esac

if [ "$version" = latest ]; then
  base=https://github.com/$repo/releases/latest/download
else
  base=https://github.com/$repo/releases/download/$version
fi
name=git-sd_${os}_${arch}.tar.gz

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
curl -fsSL "$base/$name" -o "$tmp/$name"
curl -fsSL "$base/checksums.txt" -o "$tmp/checksums.txt"

# Verify the archive against the release's checksums before installing anything.
want=$(grep " $name\$" "$tmp/checksums.txt" | cut -d' ' -f1)
[ -n "$want" ] || { echo "no checksum for $name in the release" >&2; exit 1; }
if command -v sha256sum >/dev/null 2>&1; then got=$(sha256sum "$tmp/$name" | cut -d' ' -f1); else got=$(shasum -a 256 "$tmp/$name" | cut -d' ' -f1); fi
[ "$got" = "$want" ] || { echo "checksum mismatch for $name" >&2; exit 1; }

tar -xzf "$tmp/$name" -C "$tmp" git-sd
mkdir -p "$dir"
install -m 755 "$tmp/git-sd" "$dir/git-sd"
echo "Installed git-sd to $dir/git-sd"
case ":$PATH:" in *":$dir:"*) ;; *) echo "Add $dir to your PATH to run 'git sd'." ;; esac
