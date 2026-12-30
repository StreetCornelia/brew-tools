#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
version=${1:?Usage: scripts/package.sh VERSION [OWNER/REPO]}
repo=${2:-StreetCornelia/brew-tools}
printf '%s\n' "$version" | grep -Eq '^[0-9]+\.[0-9]+\.[0-9]+$' || exit 2
printf '%s\n' "$repo" | grep -Eq '^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$' || exit 2
export CGO_ENABLED=0 COPYFILE_DISABLE=1
go test ./...
go vet ./...
tag="spcli-v$version"
# The first release predates the shared tools repository.
if [ "$version" = "0.1.0" ]; then
  tag="v$version"
fi
out="$PWD/dist/$tag"
mkdir -p "$out"
tmp=$(mktemp -d)
trap 'rm "$tmp/spcli" "$tmp/spcli.exe" 2>/dev/null || true; rmdir "$tmp"' EXIT
for arch in amd64 arm64; do
  GOOS=darwin GOARCH="$arch" go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$tmp/spcli" .
  tar -czf "$out/spcli_${version}_darwin_$arch.tar.gz" -C "$tmp" spcli
  GOOS=windows GOARCH="$arch" go build -trimpath -buildvcs=false -ldflags="-s -w" -o "$tmp/spcli.exe" .
  zip -q -j -X "$out/spcli_${version}_windows_$arch.zip" "$tmp/spcli.exe"
done
cd "$out"
shasum -a 256 spcli_"${version}"_darwin_*.tar.gz spcli_"${version}"_windows_*.zip > SHA256SUMS
base="https://github.com/$repo"
cat > spcli.rb <<RUBY
class Spcli < Formula
  desc "Forward commands to the Spotify desktop CLI"
  homepage "$base/tree/main/spcli"
  version "$version"

  on_arm do
    url "$base/releases/download/$tag/spcli_${version}_darwin_arm64.tar.gz"
    sha256 "$(awk '/darwin_arm64/ {print $1}' SHA256SUMS)"
  end

  on_intel do
    url "$base/releases/download/$tag/spcli_${version}_darwin_amd64.tar.gz"
    sha256 "$(awk '/darwin_amd64/ {print $1}' SHA256SUMS)"
  end

  depends_on :macos

  def install
    bin.install "spcli"
  end

  test do
    ENV["SPOTIFY_CLI_PATH"] = "/bin/echo"
    assert_equal "hello", shell_output("#{bin}/spcli hello").strip
  end
end
RUBY
