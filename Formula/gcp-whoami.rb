class GcpWhoami < Formula
  desc "Show GCP identity (like aws sts get-caller-identity)"
  homepage "https://github.com/murarisumit/gcp-whoami"
  url "https://github.com/murarisumit/gcp-whoami/archive/v1.0.0.tar.gz"
  sha256 "YOUR_SHA256_HERE"  # Generate with: shasum -a 256 v1.0.0.tar.gz
  license "MIT"

  depends_on "go" => :build

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w -X main.version=#{version}")
  end

  test do
    system "#{bin}/gcp-whoami", "--version"
  end
end