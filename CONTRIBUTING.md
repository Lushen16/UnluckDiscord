# Contribuindo

Obrigado por querer ajudar no UnluckDiscord. Este guia explica o mínimo para uma mudança entrar sem muita ida e volta.

## Antes de começar

- Para bug, abra uma issue com a mensagem que apareceu na janela e a saída do `Validar-rota.ps1` rodado com o Discord aberto. Ele não mostra a chave da VPN.
- Para mudança grande (nova forma de rotear o tráfego, outro sistema), abra a issue antes do pull request.
- Nunca anexe o seu arquivo `.conf` nem cole a linha `PrivateKey` em issue, pull request ou commit.

## Rodando o projeto

Precisa de Windows e do [Go](https://go.dev/dl/). Os testes rodam sem rede, sem administrador e sem Discord instalado:

```
go vet ./...
go test ./...
```

Para gerar o executável igual ao da release, com o driver WireGuardNT embutido:

```
.\Compilar.ps1
```

Gera o `UnluckDiscord.exe` na pasta do projeto. O script baixa o WireGuardNT do site oficial e confere o hash antes de embutir.

## Testes que mexem em coisa de verdade

Só rodam quando pedidos por variável de ambiente:

- `UNLUCK_REDE=1` consulta o Discord e o `/auth/info` do Proton (usuário inventado, sem senha).
- `UNLUCK_JANELA=1` abre a janela de verificação com uma página de teste.
- `UNLUCK_BANDEJA=1` põe um ícone de teste na bandeja.

Exemplo: `UNLUCK_REDE=1 go test -run AoVivo`.

## O que testar

- Se mexe no serviço, no túnel ou nas rotas (`service_windows.go`, `engine_windows.go`, `state.go`, `routes.go`, `split.go`, `watch.go`, `logtail_windows.go`): rode o programa compilado, ative, abra uma chamada e conte no pull request o que testou (assistir, transmitir, ligar e desligar nos dois modos).
- Se mexe na janela (`gui_windows.go`, `tray_windows.go` ou `frontend/`): confira os dois temas e a bandeja.
- O `Validar-rota.ps1` mostra por onde cada parte do Discord está saindo.

## Segurança

- Nenhuma chave em log ou mensagem, nem quando o erro vem de uma biblioteca: o parser oficial do WireGuard repete a chave malformada no erro, e o `redactKeys` existe por isso.
- Sem dependência nova sem necessidade.
