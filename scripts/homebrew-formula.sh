#!/bin/sh
# Prints the Homebrew formula for a sshaft release. The release workflow
# writes the output to Formula/sshaft.rb in ErtanOzdemir/homebrew-tap.
#
# Usage: scripts/homebrew-formula.sh <version> <sha256 of the source tarball>
set -eu

version=$1
sha256=$2

cat <<EOF
class Sshaft < Formula
  desc "Simple SSH companion built on OpenSSH and ~/.ssh/config"
  homepage "https://github.com/ErtanOzdemir/sshaft"
  url "https://github.com/ErtanOzdemir/sshaft/archive/refs/tags/v${version}.tar.gz"
  sha256 "${sha256}"
  license "MIT"

  depends_on "go" => :build

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w -X main.version=#{version}")
  end

  test do
    assert_match "sshaft #{version}", shell_output("#{bin}/sshaft version")
  end
end
EOF
