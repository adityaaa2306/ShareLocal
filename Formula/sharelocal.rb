class Sharelocal < Formula
  desc "Share a local HTTP development server over HTTPS"
  homepage "https://github.com/adityaaa2306/ShareLocal"
  url "https://github.com/adityaaa2306/ShareLocal.git",
      revision: "953720ebbd65a5360e252e9d37baa8bbdbcee94a"
  version "0.1.0"

  depends_on "go" => :build
  depends_on "cloudflared"

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w"), "./cmd/sharelocal"
  end

  test do
    assert_match "Usage: sharelocal", shell_output("#{bin}/sharelocal --help")
    assert_match "Expected a port", shell_output("#{bin}/sharelocal 65536 2>&1", 2)
  end
end
