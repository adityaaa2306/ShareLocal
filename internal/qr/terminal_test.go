package qr

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

// Reference matrices from Python qrcode 8.3.1 with byte mode, level L,
// mask_pattern=0, border=0, optimize=0. Hash one byte per module in row
// order (black=1). These fixtures cover each version at its exact capacity.
func TestTerminalSymbols(t *testing.T) {
	tests := []struct {
		length int
		digest string
	}{
		{17, "66396d6dc19f056a161d4428c52ab5ca4aee1ae616cc65c174c07f94a5db1d29"},
		{32, "8de06dd0e74859f16c30c00f0b8ffdc969e971ee23f36002b9e55eee18b2449c"},
		{53, "847c36d1c3ee11e560a2081c9c820d3c7d7db326dce31b1ae131d1ee9839f52b"},
		{78, "017ae41ee966ce2fa2ea32380f5da558c42ad296d8f4420af947accca8f2bf9d"},
		{106, "fc6ab333978ab9e3eb88175e7e5242b63643b608a194c1976bc527fe55e2c7d1"},
		{134, "f5a86cdbcb8fac6aae47ad1415f46392950164daa6f9c99aa2dc245645485666"},
		{154, "ab2be7b4f1620ba80f9e4633df12af1452364e54b96f9194140022581d816666"},
		{192, "d967bcb8459e5a4df41931efd600f1a487b4861912a60a9b3a9039dc3ffd2622"},
		{230, "94f5e94b9abac0f5961bca6013c9dcd073f03955be08daa7bb944f077b1db026"},
		{271, "9cd64f55583eeaa74dd9ac02bf2718d1ace75035cdbb9ad8f27a79da394c594e"},
	}
	for i, tc := range tests {
		version := i + 1
		t.Run(fmt.Sprintf("v%d", version), func(t *testing.T) {
			link := "https://" + strings.Repeat("a", tc.length-12) + ".dev"
			output, err := Terminal(link)
			if err != nil {
				t.Fatal(err)
			}
			size := 17 + 4*version
			lines := strings.Split(strings.TrimSuffix(output, "\n"), "\n")
			if len(lines) != (size+9)/2 {
				t.Fatal("wrong symbol height")
			}
			var modules []byte
			for row, line := range lines {
				if !strings.HasPrefix(line, "\x1b[30;107m") || !strings.HasSuffix(line, "\x1b[0m") {
					t.Fatal("missing colors or reset")
				}
				cells := []rune(strings.TrimSuffix(strings.TrimPrefix(line, "\x1b[30;107m"), "\x1b[0m"))
				if len(cells) != size+8 {
					t.Fatal("wrong symbol width")
				}
				for half := range 2 {
					y := 2*row + half - 4
					for col, cell := range cells {
						x := col - 4
						pattern, ok := map[rune]int{' ': 0, '▀': 1, '▄': 2, '█': 3}[cell]
						if !ok {
							t.Fatalf("unexpected character %q", cell)
						}
						value := byte(pattern >> half & 1)
						if x < 0 || y < 0 || x >= size || y >= size {
							if value != 0 {
								t.Fatal("non-white quiet zone")
							}
						} else {
							modules = append(modules, value)
						}
					}
				}
			}
			if got := fmt.Sprintf("%x", sha256.Sum256(modules)); got != tc.digest {
				t.Fatalf("matrix differs from reference: %s", got)
			}
		})
	}
}

func TestOverlongURL(t *testing.T) {
	if s, err := Terminal(strings.Repeat("a", 272)); err == nil || s != "" {
		t.Fatal("expected an error, not a truncated URL")
	}
}
