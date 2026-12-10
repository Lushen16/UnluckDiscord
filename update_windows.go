//go:build windows

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

const (
	downloadTimeout = 5 * time.Minute
	maxSetupBytes   = 200 * 1024 * 1024
	maxSumsBytes    = 64 * 1024
)

// installerArgs rodam o instalador sem perguntas: ele fecha a janela e o serviço, troca os
// arquivos, sobe o serviço de novo e reabre a janela já na versão nova.
var installerArgs = []string{"/SILENT", "/SUPPRESSMSGBOXES", "/NORESTART"}

// DownloadLatestInstaller baixa o instalador da última release para a pasta temporária e
// só devolve o caminho depois de conferir o SHA256 dele com o SHA256SUMS.txt da mesma release.
func DownloadLatestInstaller() (string, string, error) {
	release, ok := latestRelease()
	if !ok {
		return "", "", errors.New("não consegui consultar a última versão no GitHub")
	}
	if !newerThan(parseVersion(release.Tag), parseVersion(version)) {
		return "", "", errors.New("já está na versão mais nova")
	}
	if release.SetupURL == "" || release.SumsURL == "" {
		return "", "", fmt.Errorf("a versão %s não tem instalador publicado", release.Tag)
	}

	client := &http.Client{Timeout: downloadTimeout}
	sums, err := download(client, release.SumsURL, maxSumsBytes)
	if err != nil {
		return "", "", fmt.Errorf("não consegui baixar as somas da versão %s: %v", release.Tag, err)
	}
	want := expectedSHA256(string(sums), setupAssetName)
	if want == "" {
		return "", "", fmt.Errorf("o %s da versão %s não lista o instalador", sumsAssetName, release.Tag)
	}

	raw, err := download(client, release.SetupURL, maxSetupBytes)
	if err != nil {
		return "", "", fmt.Errorf("não consegui baixar o instalador: %v", err)
	}
	sum := sha256.Sum256(raw)
	if got := hex.EncodeToString(sum[:]); got != want {
		return "", "", fmt.Errorf("o instalador baixado não bate com a soma publicada (veio %s)", got)
	}

	path := filepath.Join(os.TempDir(), "UnluckDiscord-Setup-"+release.Tag+".exe")
	if err := os.WriteFile(path, raw, 0o755); err != nil {
		return "", "", err
	}
	return path, release.Tag, nil
}

// Uma leitura que chega ao limite conta como falha: arquivo cortado não pode passar adiante.
func download(client *http.Client, url string, limit int64) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "UnluckDiscord/"+version)
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("o servidor respondeu %s", res.Status)
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(raw)) > limit {
		return nil, errors.New("arquivo maior que o esperado")
	}
	if res.ContentLength >= 0 && int64(len(raw)) != res.ContentLength {
		return nil, errors.New("download incompleto")
	}
	return raw, nil
}

// Abre sem "runas" de propósito: o instalador começa como o usuário e pede o administrador
// sozinho. Assim ele lembra quem é o usuário de verdade e reabre a janela sem elevação, e o
// arrastar do .conf para a janela continua funcionando.
func runInstaller(path string) error {
	verb, _ := windows.UTF16PtrFromString("open")
	file, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	args, err := windows.UTF16PtrFromString(strings.Join(installerArgs, " "))
	if err != nil {
		return err
	}
	dir, _ := windows.UTF16PtrFromString(filepath.Dir(path))
	if err := windows.ShellExecute(0, verb, file, args, dir, windows.SW_SHOWNORMAL); err != nil {
		return fmt.Errorf("não consegui abrir o instalador: %v", err)
	}
	return nil
}
