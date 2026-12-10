<div align="center">

<img src="winres/icone-256.png" alt="" width="104">

# UnluckDiscord

### Seu Go Live de volta no Discord

Só a transmissão passa pela VPN. A voz, o jogo e o resto do computador continuam na sua conexão.

<br>

<a href="https://github.com/Lushen16/UnluckDiscord/releases/latest/download/UnluckDiscord-Setup.exe"><img src="https://img.shields.io/badge/Baixar_o_instalador-6D7CFF?style=for-the-badge&logo=windows&logoColor=white" alt="Baixar o instalador" height="44"></a>

**[Baixe aqui](https://github.com/Lushen16/UnluckDiscord/releases/latest/download/UnluckDiscord-Setup.exe)** · Windows 10 e 11 · grátis e de código aberto

<br>

[![Versão](https://img.shields.io/github/v/release/Lushen16/UnluckDiscord?style=flat-square&label=vers%C3%A3o&color=6D7CFF)](../../releases/latest)
[![Downloads](https://img.shields.io/github/downloads/Lushen16/UnluckDiscord/total?style=flat-square&label=downloads&color=9A6BFF)](../../releases)
[![Build](https://img.shields.io/github/actions/workflow/status/Lushen16/UnluckDiscord/ci.yml?style=flat-square&label=build)](../../actions)
[![Licença](https://img.shields.io/github/license/Lushen16/UnluckDiscord?style=flat-square&label=licen%C3%A7a&color=34D399)](LICENSE)

</div>

---

## O que ele faz

Desde agosto de 2026 o Discord bloqueia Go Live, compartilhamento de tela e vídeo no Brasil, por [ordem da ANPD](https://www.gov.br/anpd/pt-br/assuntos/noticias/em-medida-preventiva-anpd-determina-que-discord-suspenda-transmissoes-ao-vivo-no-brasil). O bloqueio é por região, então basta a transmissão sair por um IP de fora.

O UnluckDiscord faz isso com um túnel WireGuard que leva **só o necessário** para fora do Brasil:

| | |
| --- | --- |
| 🛡️ **Só a transmissão passa pela VPN** | Voz sem atraso e nada de ping alto no jogo. |
| ⚡ **Liga sozinho com o Windows** | Depois de ativar, é só abrir o Discord pelo atalho de sempre. |
| 🪟 **Sem janela preta** | A permissão de administrador é pedida uma vez só. |

## Como instalar

**1. Baixe e instale**

[Baixe aqui](https://github.com/Lushen16/UnluckDiscord/releases/latest/download/UnluckDiscord-Setup.exe) o `UnluckDiscord-Setup.exe` e abra. Se aparecer "O Windows protegeu o computador", clique em **Mais informações** e depois em **Executar assim mesmo**. O aviso aparece porque o programa ainda não tem assinatura digital (veja [É confiável?](#é-confiável)). No fim, a janela do UnluckDiscord abre sozinha.

**2. Escolha a VPN**

Você precisa de uma conta gratuita no [Proton VPN](https://protonvpn.com). Não precisa instalar o app do Proton. Na janela, use um dos dois caminhos:

- **Entrar com o Proton**: digite o e-mail e a senha da conta, escolha o país e pronto. O programa gera a configuração sozinho.
- **Tenho o arquivo .conf**: em [account.protonvpn.com](https://account.protonvpn.com/downloads), vá em **Downloads** e depois em **WireGuard configuration**. Escolha **Windows** e um servidor gratuito fora do Brasil, clique em **Create** e baixe. O arquivo aparece sozinho na janela.

Qualquer outra VPN que entregue um arquivo WireGuard também serve.

**3. Clique em Ativar**

Responda **Sim** no aviso do Windows. Pronto: o túnel fica ligado e volta sozinho toda vez que o computador liga. Abra o Discord pelo atalho de sempre e o Go Live funciona.

> Se o Discord já estava aberto, a janela avisa para reiniciá-lo, para as conexões antigas também passarem pelo túnel.

## No dia a dia

Você não precisa fazer nada. A janela fica na bandeja, perto do relógio, e serve para:

- ver em que país o Discord enxerga você;
- ligar e desligar o túnel;
- trocar de servidor;
- escolher o que passa pela VPN.

| Pela VPN | O que acontece |
| --- | --- |
| **Só o Go Live** (padrão) | A transmissão passa pelo túnel. A voz e as mensagens seguem direto, sem atraso. A câmera não abre para quem assiste. |
| **O Discord inteiro** | A câmera também funciona, mas a voz passa pela VPN e fica mais lenta. |

Depois de trocar o modo, saia e entre de novo na chamada.

## Atualizações

Quando sai uma versão nova, a janela mostra no topo **"Você está na versão X e a Y já saiu"**. Clique em **Atualizar agora** e o resto é automático:

1. A janela baixa o instalador novo.
2. Confere o SHA-256 dele com o publicado na release.
3. Instala.
4. Reabre a janela já atualizada.

O túnel volta sozinho com a mesma configuração.

## FAQ

<details>
<summary><strong>Preciso abrir o programa toda vez?</strong></summary>
<br>

Não. O túnel roda num serviço do Windows que liga junto com o computador. A janela só serve para ativar, ver o estado ou trocar alguma coisa.
</details>

<details>
<summary><strong>Vai deixar minha internet lenta?</strong></summary>
<br>

No modo **Só o Go Live**, não. Só a transmissão dá a volta pelo servidor da VPN, e quem assiste vê a imagem com um pouco mais de atraso. Se travar, troque de servidor pela janela: o plano gratuito do Proton às vezes fica cheio.
</details>

<details>
<summary><strong>É seguro digitar a senha do Proton?</strong></summary>
<br>

É. A senha não é enviada nem gravada: o login usa o SRP do Proton, que prova que você conhece a senha sem transmiti-la. A chave da VPN é gerada no seu computador e fica numa pasta que só o sistema e os administradores leem.
</details>

<details>
<summary><strong>Vou tomar ban?</strong></summary>
<br>

O programa muda só a rota da conexão, igual a uma VPN. Ele não modifica o Discord nem automatiza nada. Mesmo assim não existe garantia, e a decisão é sua.
</details>

<details>
<summary><strong>Funciona no Discord PTB, Canary e no navegador?</strong></summary>
<br>

No estável, no PTB e no Canary, sim. No navegador, use o modo **O Discord inteiro**.
</details>

<details>
<summary><strong>Como desinstalar?</strong></summary>
<br>

Clique em **Desinstalar**, no canto de baixo da janela, ou remova em **Configurações > Aplicativos**. Os dois caminhos removem tudo, inclusive o serviço e o driver do túnel.
</details>

<details>
<summary><strong>Deu problema</strong></summary>
<br>

- **"Servidor sem resposta"**: o servidor da VPN caiu. O Discord continua funcionando, só sem Go Live. Troque de servidor ou espere ele voltar.
- **"O Discord ainda vê o Brasil"**: o servidor escolhido não tirou você do Brasil. Escolha um de outro país.
- **Erro 2012 ou Go Live bloqueado**: desative plugins de bypass do Vencord ou BetterDiscord. Lembre que quem assiste também precisa estar liberado.
- **"Não consegui criar o adaptador de rede"**: adicione o `C:\Program Files\UnluckDiscord\UnluckDiscord.exe` às exceções do antivírus e desligue outras VPNs.

Não resolveu? Abra uma [issue](../../issues) com um print da janela e o arquivo `%APPDATA%\UnluckDiscord\janela.log`.
</details>

## É confiável?

O executável é compilado pelo GitHub Actions direto deste código, com log público na aba [Actions](../../actions). Cada release traz um `SHA256SUMS.txt` para você conferir o que baixou:

```powershell
Get-FileHash .\UnluckDiscord-Setup.exe -Algorithm SHA256
```

Se o resultado não bater com a linha do `SHA256SUMS.txt`, apague o arquivo. O driver de rede é o WireGuardNT oficial, assinado pela WireGuard LLC e sem nenhuma modificação. A única consulta que a janela faz por conta própria é ao GitHub, para saber se existe versão nova, e ela não envia nenhum dado seu.

## Para desenvolvedores

Você precisa do [Go](https://go.dev/dl/) e, para gerar o instalador, do [Inno Setup 6](https://jrsoftware.org/isinfo.php) (`winget install JRSoftware.InnoSetup`). No PowerShell, na pasta do projeto:

```powershell
.\Compilar.ps1 -Versao v1.2.0                     # gera o UnluckDiscord.exe
.\installer\Gerar-instalador.ps1 -Versao v1.2.0   # gera o dist\UnluckDiscord-Setup.exe
go test ./...                                     # testes, sem rede e sem administrador
```

**Para publicar uma versão**, crie a tag e envie:

```powershell
git tag v1.2.0
git push origin v1.2.0
```

O GitHub Actions compila, gera o instalador e as somas e publica a release. Quem já tem o programa instalado recebe o aviso de atualização. Só tags no formato `vX.Y.Z` geram aviso.

<details>
<summary><strong>Como funciona por dentro</strong></summary>
<br>

Um executável só faz três papéis:

- aberto normalmente, é a janela, feita com [Wails](https://wails.io) (HTML, CSS e JavaScript no WebView2, e o resto em Go);
- com `-service`, é o serviço do Windows que mantém o túnel;
- com `-install` e `-uninstall`, instala e remove esse serviço.

O serviço cria um adaptador com o driver WireGuardNT e coloca nele rotas só para os endereços do Discord. Rota mais específica vence a rota padrão, então só esse tráfego entra no túnel.

No modo **Só o Go Live**, o serviço acompanha o `renderer_js.log` do Discord e põe cada transmissão no túnel só enquanto ela está aberta.

As rotas só entram depois que o servidor da VPN responde. Se ele parar de responder, elas saem, e o Discord nunca fica sem conexão.

A janela e o serviço conversam por um named pipe que só o sistema, os administradores e o dono da instalação acessam.
</details>

## Licença e atribuição

O UnluckDiscord é distribuído sob **GPL-3.0** (veja `LICENSE`). É derivado de
projeto GPL-3.0 de terceiros; autores, trechos reaproveitados e avisos legais
estão no `NOTICE.md`. A ideia do túnel WireGuard veio do
[GoLiveBypass](https://github.com/bezumiya/GoLiveBypass) e o login no Proton
segue o [protonvpn-wg-confgen](https://github.com/hatemosphere/protonvpn-wg-confgen),
ambos GPL-3.0.

O túnel usa o driver WireGuardNT e as bibliotecas `wireguard-windows` e `wireguard-go`, da WireGuard LLC, a janela usa o Wails e o login usa o `go-srp` do Proton, cada um sob a sua licença. A licença do driver vai junto no instalador e no `.zip`, em `LICENCA-WireGuardNT.txt`. WireGuard é marca registrada de Jason A. Donenfeld, e este projeto não tem relação com ele.
