#!/bin/bash
set -e

if [ -z "$1" ]; then
  echo "Usage: $0 <version>"
  echo "Example: $0 v0.1.0"
  exit 1
fi

VERSION=$1
REPO="cobyism/boo"
RELEASE_URL="https://api.github.com/repos/$REPO/releases/tags/$VERSION"

# Fetch release data
RELEASE=$(curl -s "$RELEASE_URL")
if echo "$RELEASE" | grep -q "Not Found"; then
  echo "Release $VERSION not found"
  exit 1
fi

# Fetch repo description
REPO_DATA=$(curl -s "https://api.github.com/repos/$REPO")
DESC=$(echo "$REPO_DATA" | jq -r '.description')

# Download checksums.txt from the release
CHECKSUMS=$(curl -sL "https://github.com/$REPO/releases/download/$VERSION/checksums.txt")

# Extract checksums for each platform
get_checksum() {
  local pattern=$1
  echo "$CHECKSUMS" | grep "$pattern" | awk '{print $1}' | head -1
}

SHA_DARWIN_ARM64=$(get_checksum "darwin_arm64")
SHA_DARWIN_AMD64=$(get_checksum "darwin_amd64")
SHA_LINUX_ARM64=$(get_checksum "linux_arm64")
SHA_LINUX_AMD64=$(get_checksum "linux_amd64")

if [ -z "$SHA_DARWIN_ARM64" ] || [ -z "$SHA_DARWIN_AMD64" ]; then
  echo "Error: Could not fetch checksums from release"
  exit 1
fi

cat > /tmp/boo-formula.rb << 'FORMULA'
class Boo < Formula
  desc "DESC"
  homepage "https://github.com/cobyism/boo"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/cobyism/boo/releases/download/VERSION_TAG/boo_VERSION_FILENAME_darwin_arm64.tar.gz"
      sha256 "SHA_DARWIN_ARM64"
    end
    on_intel do
      url "https://github.com/cobyism/boo/releases/download/VERSION_TAG/boo_VERSION_FILENAME_darwin_amd64.tar.gz"
      sha256 "SHA_DARWIN_AMD64"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/cobyism/boo/releases/download/VERSION_TAG/boo_VERSION_FILENAME_linux_arm64.tar.gz"
      sha256 "SHA_LINUX_ARM64"
    end
    on_intel do
      url "https://github.com/cobyism/boo/releases/download/VERSION_TAG/boo_VERSION_FILENAME_linux_amd64.tar.gz"
      sha256 "SHA_LINUX_AMD64"
    end
  end

  def install
    bin.install "boo"
  end

  test do
    assert_match "boo", shell_output("#{bin}/boo --version")
  end
end
FORMULA

# Replace placeholders
VERSION_FILENAME=${VERSION#v}
VERSION_TAG=$VERSION
sed -i.bak "s|DESC|$DESC|g" /tmp/boo-formula.rb
sed -i.bak "s/VERSION_TAG/$VERSION_TAG/g" /tmp/boo-formula.rb
sed -i.bak "s/VERSION_FILENAME/$VERSION_FILENAME/g" /tmp/boo-formula.rb
sed -i.bak "s/SHA_DARWIN_ARM64/$SHA_DARWIN_ARM64/g" /tmp/boo-formula.rb
sed -i.bak "s/SHA_DARWIN_AMD64/$SHA_DARWIN_AMD64/g" /tmp/boo-formula.rb
sed -i.bak "s/SHA_LINUX_ARM64/$SHA_LINUX_ARM64/g" /tmp/boo-formula.rb
sed -i.bak "s/SHA_LINUX_AMD64/$SHA_LINUX_AMD64/g" /tmp/boo-formula.rb
rm /tmp/boo-formula.rb.bak

cat /tmp/boo-formula.rb
