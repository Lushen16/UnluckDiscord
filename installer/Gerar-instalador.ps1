# Gera o dist\UnluckDiscord-Setup.exe a partir do UnluckDiscord.exe já compilado. A release
# chama este mesmo script depois do Compilar.ps1, então o instalador de casa e o publicado
# saem do mesmo caminho.
#
# uso: .\Compilar.ps1 -Versao v2.0.0
#      .\installer\Gerar-instalador.ps1 -Versao v2.0.0
#
# Precisa do Inno Setup 6. O script procura o ISCC.exe no PATH e nas pastas padrão; num
# lugar diferente, passe -Iscc com o caminho.

[CmdletBinding()]
param(
    [string]$Versao = 'dev',
    [string]$Iscc = ''
)

$ErrorActionPreference = 'Stop'
$raiz = Split-Path -Parent $PSScriptRoot
Set-Location -LiteralPath $raiz

foreach ($arquivo in 'UnluckDiscord.exe', 'LICENSE', 'NOTICE.md', 'LICENCA-WireGuardNT.txt') {
    if (-not (Test-Path -LiteralPath (Join-Path $raiz $arquivo))) {
        throw "Falta $arquivo na raiz do projeto. Rode o Compilar.ps1 antes."
    }
}

if (-not $Iscc) {
    $candidatos = @(
        (Get-Command ISCC.exe -ErrorAction SilentlyContinue | Select-Object -ExpandProperty Source -First 1),
        (Join-Path ${env:ProgramFiles(x86)} 'Inno Setup 6\ISCC.exe'),
        (Join-Path $env:ProgramFiles 'Inno Setup 6\ISCC.exe'),
        (Join-Path $env:LOCALAPPDATA 'Programs\Inno Setup 6\ISCC.exe')
    )
    $Iscc = $candidatos | Where-Object { $_ -and (Test-Path -LiteralPath $_) } | Select-Object -First 1
}
if (-not $Iscc -or -not (Test-Path -LiteralPath $Iscc)) {
    throw 'Não achei o ISCC.exe do Inno Setup 6. Instale (winget install JRSoftware.InnoSetup) ou passe -Iscc.'
}

# Recurso de versão só aceita número, igual ao Compilar.ps1: build fora de tag entra como 0.0.0.
$numero = $Versao -replace '^v', ''
if ($numero -notmatch '^\d+(\.\d+)*$') { $numero = '0.0.0' }

$dist = Join-Path $raiz 'dist'
New-Item -ItemType Directory -Force -Path $dist | Out-Null

# O Inno só aceita .ico como ícone do instalador. Os PNGs do winres viram um .ico com as
# imagens guardadas em PNG, que o Windows lê desde o Vista.
$tamanhos = 16, 24, 32, 48, 64, 256
$imagens = foreach ($t in $tamanhos) {
    $png = Join-Path $raiz "winres\icone-$t.png"
    if (-not (Test-Path -LiteralPath $png)) { throw "Falta winres\icone-$t.png." }
    [pscustomobject]@{ Tamanho = $t; Bytes = [IO.File]::ReadAllBytes($png) }
}
$ico = New-Object IO.MemoryStream
$escrita = New-Object IO.BinaryWriter($ico)
$escrita.Write([UInt16]0)
$escrita.Write([UInt16]1)
$escrita.Write([UInt16]$imagens.Count)
$posicao = 6 + 16 * $imagens.Count
foreach ($imagem in $imagens) {
    $lado = if ($imagem.Tamanho -ge 256) { 0 } else { $imagem.Tamanho }
    $escrita.Write([byte]$lado)
    $escrita.Write([byte]$lado)
    $escrita.Write([byte]0)
    $escrita.Write([byte]0)
    $escrita.Write([UInt16]1)
    $escrita.Write([UInt16]32)
    $escrita.Write([UInt32]$imagem.Bytes.Length)
    $escrita.Write([UInt32]$posicao)
    $posicao += $imagem.Bytes.Length
}
foreach ($imagem in $imagens) { $escrita.Write($imagem.Bytes) }
$escrita.Flush()
[IO.File]::WriteAllBytes((Join-Path $dist 'UnluckDiscord.ico'), $ico.ToArray())
$escrita.Dispose()

& $Iscc "/DAppVersion=$numero" "/DAppVersionTag=$Versao" (Join-Path $PSScriptRoot 'UnluckDiscord.iss')
if ($LASTEXITCODE -ne 0) { throw "O ISCC falhou (código $LASTEXITCODE)." }

Write-Host "Pronto: dist\UnluckDiscord-Setup.exe ($Versao)."
