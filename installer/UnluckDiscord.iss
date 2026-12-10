; Instalador do UnluckDiscord. Quem compila é o Gerar-instalador.ps1, que passa a versão e
; monta o ícone antes; o UnluckDiscord.exe tem que já estar compilado na raiz do projeto.
;
; A pasta é fixa em Arquivos de Programas: o serviço e a janela procuram o executável lá,
; então o instalador não deixa escolher outra.

#ifndef AppVersion
  #define AppVersion "0.0.0"
#endif
#ifndef AppVersionTag
  #define AppVersionTag "dev"
#endif

[Setup]
; O AppId identifica o programa na lista de aplicativos do Windows. Trocar quebra a
; atualização por cima: o Windows passaria a ver dois programas diferentes.
AppId={{8018176D-8C51-4619-B254-A6DCF22D4D4B}
AppName=UnluckDiscord
AppVersion={#AppVersionTag}
AppVerName=UnluckDiscord {#AppVersionTag}
AppPublisher=Yago Luis
AppPublisherURL=https://github.com/Lushen16/UnluckDiscord
AppSupportURL=https://github.com/Lushen16/UnluckDiscord#faq
AppUpdatesURL=https://github.com/Lushen16/UnluckDiscord/releases/latest
AppCopyright=Copyright (C) 2026 Yago Luis. GPL-3.0.
VersionInfoVersion={#AppVersion}
VersionInfoProductVersion={#AppVersion}
VersionInfoDescription=Instalador do UnluckDiscord

DefaultDirName={autopf}\UnluckDiscord
DisableDirPage=yes
DisableProgramGroupPage=yes
DisableReadyPage=yes
UsePreviousAppDir=no

PrivilegesRequired=admin
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
MinVersion=10.0

OutputDir=..\dist
OutputBaseFilename=UnluckDiscord-Setup
SetupIconFile=..\dist\UnluckDiscord.ico
UninstallDisplayIcon={app}\UnluckDiscord.exe
UninstallDisplayName=UnluckDiscord
Compression=lzma2/max
SolidCompression=yes
WizardStyle=modern
; A janela e o serviço são fechados no PrepareToInstall, do jeito certo para cada um.
CloseApplications=no
RestartApplications=no

[Languages]
Name: "ptbr"; MessagesFile: "compiler:Languages\BrazilianPortuguese.isl"

[Tasks]
Name: "atalhodesktop"; Description: "Criar atalho na área de trabalho"; Flags: unchecked

[Files]
Source: "..\UnluckDiscord.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\LICENSE"; DestDir: "{app}"; DestName: "LICENSE.txt"; Flags: ignoreversion
Source: "..\NOTICE.md"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\LICENCA-WireGuardNT.txt"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
; Mesmo caminho do atalho que o próprio programa cria ao instalar o serviço, então não
; aparecem dois no menu Iniciar.
Name: "{autoprograms}\UnluckDiscord"; Filename: "{app}\UnluckDiscord.exe"; Comment: "Go Live de volta no Discord"
Name: "{autodesktop}\UnluckDiscord"; Filename: "{app}\UnluckDiscord.exe"; Tasks: atalhodesktop

[Run]
; Sem skipifsilent: na atualização pela janela o instalador roda em /SILENT e reabre a
; janela já na versão nova. A janela abre sem administrador, como o usuário que instalou.
Filename: "{app}\UnluckDiscord.exe"; Description: "Abrir o UnluckDiscord"; Flags: nowait postinstall runasoriginaluser

[UninstallRun]
; O -uninstall do próprio programa tira o serviço, o driver do WireGuard, a configuração
; protegida em ProgramData e o atalho. O -quiet deixa o aviso final por conta do desinstalador.
Filename: "{app}\UnluckDiscord.exe"; Parameters: "-uninstall -quiet"; Flags: runhidden waituntilterminated; RunOnceId: "RemoverServico"

[Code]
const
  ServiceName = 'UnluckDiscord';

var
  ServiceInstalled: Boolean;

function RunHidden(const FileName, Params: String): Integer;
var
  Code: Integer;
begin
  if not Exec(FileName, Params, '', SW_HIDE, ewWaitUntilTerminated, Code) then
    Code := -1;
  Result := Code;
end;

// O sc query sai com 0 quando o serviço existe e com 1060 quando não existe.
function ServiceExists(): Boolean;
begin
  Result := RunHidden(ExpandConstant('{sys}\sc.exe'), 'query ' + ServiceName) = 0;
end;

// A janela costuma estar na bandeja e o serviço segura o executável: os dois saem antes da
// cópia. O net stop espera o serviço parar de verdade, e o túnel cai só durante a troca.
procedure StopUnluck();
begin
  RunHidden(ExpandConstant('{sys}\taskkill.exe'), '/F /IM UnluckDiscord.exe');
  RunHidden(ExpandConstant('{sys}\net.exe'), 'stop ' + ServiceName);
  // O serviço parado ainda pode levar um instante para soltar o arquivo.
  Sleep(1000);
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  ServiceInstalled := ServiceExists();
  StopUnluck();
  Result := '';
end;

// O serviço aponta para o mesmo caminho, então subir de novo já roda a versão nova, com a
// configuração que estava guardada. Numa instalação nova ainda não há serviço: ele nasce
// quando a pessoa clica em Ativar na janela.
procedure CurStepChanged(CurStep: TSetupStep);
begin
  if (CurStep = ssPostInstall) and ServiceInstalled then
    RunHidden(ExpandConstant('{sys}\net.exe'), 'start ' + ServiceName);
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
begin
  if CurUninstallStep = usUninstall then
    RunHidden(ExpandConstant('{sys}\taskkill.exe'), '/F /IM UnluckDiscord.exe');
end;
