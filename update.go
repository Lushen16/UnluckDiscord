package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Preenchida no build pelo -ldflags. Quem compila na mao fica em "dev" e nunca e avisado
// de versao nova: comparar um binario local com a ultima release so daria alarme falso.
var version = "dev"

const (
	releasesAPI  = "https://api.github.com/repos/Lushen16/UnluckDiscord/releases/latest"
	releasesPage = "https://github.com/Lushen16/UnluckDiscord/releases/latest"
	// Nome fixo do instalador e das somas em toda release: e por ele que a janela acha o
	// arquivo certo para baixar quando sai versao nova.
	setupAssetName = "UnluckDiscord-Setup.exe"
	sumsAssetName  = "SHA256SUMS.txt"
	assetURLPrefix = "https://github.com/Lushen16/UnluckDiscord/releases/download/"
	updateTimeout  = 4 * time.Second
	maxUpdateBody  = 1024 * 1024
)

// NewerRelease devolve a tag da ultima release quando ela e mais nova que esta. Build "dev"
// nunca e comparado: um binario local contra a ultima release so daria alarme falso.
func NewerRelease() string {
	current := parseVersion(version)
	if current == nil {
		return ""
	}
	release, ok := latestRelease()
	if !ok || !newerThan(parseVersion(release.Tag), current) {
		return ""
	}
	return release.Tag
}

type releaseInfo struct {
	Tag      string
	SetupURL string
	SumsURL  string
}

// Os enderecos vem da resposta da API, e so valem os que apontam para os arquivos das
// releases deste repositorio: o instalador baixado vai rodar como administrador.
func assetURLs(tag string, assets []releaseAsset) (setup, sums string) {
	prefix := assetURLPrefix + tag + "/"
	for _, asset := range assets {
		if !strings.HasPrefix(asset.URL, prefix) {
			continue
		}
		switch asset.Name {
		case setupAssetName:
			setup = asset.URL
		case sumsAssetName:
			sums = asset.URL
		}
	}
	return setup, sums
}

type releaseAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

// expectedSHA256 acha a soma de um arquivo no SHA256SUMS.txt, no formato "<hash>  <nome>"
// que a release grava. Devolve vazio quando o arquivo nao esta listado ou a linha nao
// tem um hash valido.
func expectedSHA256(sums, name string) string {
	for _, line := range strings.Split(sums, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 || fields[1] != name {
			continue
		}
		hash := strings.ToLower(fields[0])
		if len(hash) != 64 || strings.Trim(hash, "0123456789abcdef") != "" {
			return ""
		}
		return hash
	}
	return ""
}

// Falha em silencio de proposito: sem rede, com a API fora do ar ou no limite de requisicoes,
// o programa nao tem nada de util a dizer e o assunto dele e outro.
func latestRelease() (releaseInfo, bool) {
	client := &http.Client{Timeout: updateTimeout}

	req, err := http.NewRequest(http.MethodGet, releasesAPI, nil)
	if err != nil {
		return releaseInfo{}, false
	}
	// A API do GitHub recusa requisicao sem User-Agent.
	req.Header.Set("User-Agent", "UnluckDiscord/"+version)
	req.Header.Set("Accept", "application/vnd.github+json")

	res, err := client.Do(req)
	if err != nil {
		return releaseInfo{}, false
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return releaseInfo{}, false
	}

	var payload struct {
		Tag    string         `json:"tag_name"`
		Assets []releaseAsset `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxUpdateBody)).Decode(&payload); err != nil {
		return releaseInfo{}, false
	}
	setup, sums := assetURLs(payload.Tag, payload.Assets)
	return releaseInfo{Tag: payload.Tag, SetupURL: setup, SumsURL: sums}, true
}

// Mesma comparacao numerica que acha a pasta app-<versao> mais nova do Discord. Sufixo de
// pre-lancamento nao vira numero, entao uma v2.0.0-beta simplesmente nao e anunciada.
func parseVersion(raw string) []int {
	var parts []int
	for _, piece := range strings.Split(strings.TrimPrefix(strings.TrimSpace(raw), "v"), ".") {
		number, err := strconv.Atoi(piece)
		if err != nil {
			return nil
		}
		parts = append(parts, number)
	}
	return parts
}
