package main

import (
	"strings"
	"testing"
)

func TestParseVersion(t *testing.T) {
	got := parseVersion(" v1.2.3 ")
	want := []int{1, 2, 3}

	if len(got) != len(want) {
		t.Fatalf("parseVersion = %v, queria %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("parseVersion = %v, queria %v", got, want)
		}
	}

	// Sem numero nao ha comparacao, e a versao nova deixa de ser anunciada em vez de virar
	// alarme falso: e o caso do binario compilado na mao e o do pre-lancamento.
	for _, raw := range []string{"dev", "v2.0.0-beta", ""} {
		if got := parseVersion(raw); got != nil {
			t.Errorf("parseVersion(%q) = %v, queria nil", raw, got)
		}
	}
}

func TestNewerThanRelease(t *testing.T) {
	if !newerThan(parseVersion("v1.2.0"), parseVersion("v1.1.9")) {
		t.Error("v1.2.0 deveria ser mais nova que v1.1.9")
	}
	if newerThan(parseVersion("v1.2.0"), parseVersion("v1.2.0")) {
		t.Error("a mesma versao nao deveria virar aviso de atualizacao")
	}
}

func TestAssetURLs(t *testing.T) {
	base := "https://github.com/Lushen16/UnluckDiscord/releases/download/v1.2.0/"
	assets := []releaseAsset{
		{Name: "UnluckDiscord-Setup.exe", URL: base + "UnluckDiscord-Setup.exe"},
		{Name: "SHA256SUMS.txt", URL: base + "SHA256SUMS.txt"},
		{Name: "UnluckDiscord.exe", URL: base + "UnluckDiscord.exe"},
	}
	setup, sums := assetURLs("v1.2.0", assets)
	if setup != base+"UnluckDiscord-Setup.exe" || sums != base+"SHA256SUMS.txt" {
		t.Fatalf("assetURLs = %q, %q", setup, sums)
	}

	// Endereço fora das releases deste repositório, ou de outra tag, não serve: o
	// instalador baixado roda como administrador.
	estranhos := []releaseAsset{
		{Name: "UnluckDiscord-Setup.exe", URL: "https://example.com/UnluckDiscord-Setup.exe"},
		{Name: "SHA256SUMS.txt", URL: "https://github.com/Lushen16/UnluckDiscord/releases/download/v1.1.0/SHA256SUMS.txt"},
	}
	if setup, sums := assetURLs("v1.2.0", estranhos); setup != "" || sums != "" {
		t.Fatalf("assetURLs aceitou endereço estranho: %q, %q", setup, sums)
	}
}

func TestExpectedSHA256(t *testing.T) {
	hash := "9C73C3BAE7ED48D44112A0F48E66742C00090BDB5BEF71D9D3C056C66E97B732"
	sums := "AAAA  outro.zip\r\n" + hash + "  UnluckDiscord-Setup.exe\r\n"
	if got := expectedSHA256(sums, "UnluckDiscord-Setup.exe"); got != strings.ToLower(hash) {
		t.Fatalf("expectedSHA256 = %q", got)
	}
	for _, caso := range []string{"", "xyz  UnluckDiscord-Setup.exe", hash + "  UnluckDiscord.exe"} {
		if got := expectedSHA256(caso, "UnluckDiscord-Setup.exe"); got != "" {
			t.Errorf("expectedSHA256(%q) = %q, queria vazio", caso, got)
		}
	}
}
