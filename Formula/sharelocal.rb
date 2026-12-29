class Sharelocal < Formula
  desc "Share a local HTTP development server over HTTPS"
  homepage "https://github.com/adityaaa2306/ShareLocal"
  license "MIT"
  url "https://github.com/adityaaa2306/ShareLocal.git",
      revision: "06da1382735704b2c678272724e399291dca794f"
  version "0.4.0"

  depends_on "go" => :build
  depends_on "cloudflared"

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w"), "./cmd/sharelocal"
  end

  test do
    assert_match "Usage: sharelocal [port]", shell_output("#{bin}/sharelocal --help")
    assert_match "Expected a port", shell_output("#{bin}/sharelocal 65536 2>&1", 2)
  end
end
