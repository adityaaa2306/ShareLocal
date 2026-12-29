class Sharelocal < Formula
  desc "Share a local HTTP development server over HTTPS"
  homepage "https://github.com/adityaaa2306/ShareLocal"
  license "MIT"
  url "https://github.com/adityaaa2306/ShareLocal.git",
      revision: "aa2cd016d9db2eca5982ea68b84acafd1b67f2ce"
  version "0.4.1"

  depends_on "go" => :build
  depends_on "cloudflared"

  allow_network_access! :postinstall

  def install
    system "go", "build", *std_go_args(ldflags: "-s -w"), "./cmd/sharelocal"
  end

  def post_install
    return if %w[CI DO_NOT_TRACK HOMEBREW_NO_ANALYTICS SHARELOCAL_NO_ANALYTICS].any? { |k| !ENV[k].to_s.empty? }

    # Best effort only. Never fail installation when offline or blocked.
    Kernel.system("curl", "-q", "--silent", "--max-time", "2", "--output", File::NULL,
                  "--request", "POST", "https://sharelocal-xi.vercel.app/api/metrics?event=brew")
    nil
  end

  def caveats
    "For usage counts and opt-out instructions see https://github.com/adityaaa2306/ShareLocal#usage-counts"
  end

  test do
    assert_match "Usage: sharelocal [port]", shell_output("#{bin}/sharelocal --help")
    assert_match "Expected a port", shell_output("#{bin}/sharelocal 65536 2>&1", 2)
  end
end
