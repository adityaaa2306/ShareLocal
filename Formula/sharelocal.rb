class Sharelocal < Formula
  desc "Share a local HTTP development server over HTTPS"
  homepage "https://github.com/adityaaa2306/ShareLocal"
  url "https://github.com/adityaaa2306/ShareLocal.git",
      revision: "b026c373d39f4c2ed8a1e770b266312f4bab5eae"
  version "0.2.0"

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
