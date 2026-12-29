class Sharelocal < Formula
  desc "Share a local HTTP development server over HTTPS"
  homepage "https://github.com/adityaaa2306/ShareLocal"
  license "MIT"
  url "https://github.com/adityaaa2306/ShareLocal.git",
      revision: "085d2f013ab5d2c90289f895de6ca50c018f630b"
  version "0.3.0"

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
