<#
.SYNOPSIS
  Helper para rodar o Nuevo GUI no Windows.

.EXAMPLE
  .\run.ps1 dev       # desenvolvimento com hot reload
  .\run.ps1 build     # compila em build\bin\nuevo_gui.exe
  .\run.ps1 nsis      # compila + gera o instalador
  .\run.ps1 webview2  # instala o WebView2 Runtime (só se faltar)
  .\run.ps1           # executa o app já compilado
#>
param(
  [ValidateSet('dev', 'build', 'nsis', 'run', 'webview2')]
  [string]$Command = 'run'
)

$ErrorActionPreference = 'Stop'

# A janela não pode fechar sem o usuário ler o erro — é exatamente esse o
# sintoma que torna o problema indiagnosticável quando se clica no script.
trap {
  Write-Host ''
  Write-Host "ERRO: $_" -ForegroundColor Red
  Write-Host ''
  if ($Host.Name -eq 'ConsoleHost') { Read-Host 'Pressione Enter para fechar' }
  exit 1
}

function Test-Tool($name, $hint) {
  if (-not (Get-Command $name -ErrorAction SilentlyContinue)) {
    throw "'$name' não encontrado no PATH.`n  -> $hint"
  }
}

# GUID do WebView2 Evergreen Runtime no EdgeUpdate — é o método de detecção que a
# própria Microsoft documenta.
$script:WebView2Guid = '{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}'

# Devolve a versão instalada, ou $null. São três chaves possíveis: instalação
# machine-wide num Windows 64 bits, num 32 bits, e instalação por usuário. Olhar
# só a primeira faz o script acusar ausência em máquina que tem o runtime.
function Get-WebView2Version {
  $roots = @(
    'HKLM:\SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients'
    'HKLM:\SOFTWARE\Microsoft\EdgeUpdate\Clients'
    'HKCU:\SOFTWARE\Microsoft\EdgeUpdate\Clients'
  )
  foreach ($root in $roots) {
    $pv = (Get-ItemProperty -ErrorAction SilentlyContinue `
             (Join-Path $root $script:WebView2Guid)).pv
    # Uma chave órfã com pv vazio ou 0.0.0.0 sobra de desinstalação: não conta.
    if ($pv -and $pv -ne '0.0.0.0') { return $pv }
  }
  return $null
}

# Instala pelo bootstrapper Evergreen oficial. O 'winget install
# Microsoft.EdgeWebView2Runtime' parece travar para sempre porque este mesmo
# bootstrapper baixa ~150 MB num processo filho destacado, e o winget espera essa
# árvore terminar sem repassar progresso nenhum.
function Install-WebView2 {
  $pv = Get-WebView2Version
  if ($pv) {
    Write-Host "WebView2 Runtime já instalado (versão $pv). Nada a fazer." -ForegroundColor Green
    return
  }

  $url = 'https://go.microsoft.com/fwlink/p/?LinkId=2124703'
  $exe = Join-Path $env:TEMP 'MicrosoftEdgeWebview2Setup.exe'

  Write-Host 'Baixando o instalador do WebView2 Runtime...' -ForegroundColor Cyan
  Invoke-WebRequest $url -OutFile $exe -UseBasicParsing

  # -Verb RunAs traz o UAC para a frente; escondido atrás do terminal ele é
  # indistinguível de um travamento. -Wait garante que só seguimos no fim real.
  Write-Host 'Instalando (aceite o prompt do UAC; o download é de ~150 MB)...' -ForegroundColor Cyan
  $proc = Start-Process -FilePath $exe -ArgumentList '/silent', '/install' -Verb RunAs -Wait -PassThru

  $pv = Get-WebView2Version
  if (-not $pv) {
    throw "instalação do WebView2 terminou com código $($proc.ExitCode) mas o runtime" +
          " continua ausente.`n  -> baixe manualmente em https://developer.microsoft.com/microsoft-edge/webview2/"
  }
  Write-Host "WebView2 Runtime instalado (versão $pv)." -ForegroundColor Green
}

# ---- preflight ----
# Falhar aqui, com mensagem, em vez de morrer no meio do build.

# Toolchain só é exigido para compilar. Rodar um .exe já pronto não precisa de
# Go, Node nem Wails — é o caso de quem baixou o binário de uma release.
if ($Command -in 'dev', 'build', 'nsis') {
  Test-Tool 'go'   'Instale com: winget install GoLang.Go (e reabra o terminal)'
  Test-Tool 'node' 'Instale com: winget install OpenJS.NodeJS (e reabra o terminal)'

  # O wails costuma ficar em %USERPROFILE%\go\bin, que não entra no PATH sozinho.
  $goBin = Join-Path (& go env GOPATH) 'bin'
  if ($env:Path -notlike "*$goBin*") { $env:Path = "$env:Path;$goBin" }

  Test-Tool 'wails' @'
Instale com:
    go install github.com/wailsapp/wails/v2/cmd/wails@latest
  E adicione ao PATH permanentemente:
    Configurações -> Sistema -> Sobre -> Configurações avançadas do sistema
    -> Variáveis de Ambiente -> Path do usuário -> %USERPROFILE%\go\bin
'@
}

# O instalador nativo não adiciona %USERPROFILE%\.local\bin ao PATH, então
# Get-Command sozinho acusa ausência em máquina que tem o CLI. Estes são os
# mesmos diretórios que o app varre em claudebin_windows.go.
function Test-ClaudeCli {
  if (Get-Command claude -ErrorAction SilentlyContinue) { return $true }
  $dirs = @(
    (Join-Path $env:USERPROFILE '.local\bin')
    (Join-Path $env:USERPROFILE '.claude\local')
    (Join-Path $env:LOCALAPPDATA 'Programs\claude')
    (Join-Path $env:APPDATA 'npm')
  )
  foreach ($d in $dirs) {
    foreach ($n in 'claude.exe', 'claude.cmd', 'claude.bat', 'claude.ps1') {
      if (Test-Path -PathType Leaf (Join-Path $d $n)) { return $true }
    }
  }
  return $false
}

if ($Command -ne 'webview2' -and -not (Test-ClaudeCli)) {
  Write-Host 'aviso: Claude CLI não encontrado.' -ForegroundColor Yellow
  Write-Host '       Instale com: irm https://claude.ai/install.ps1 | iex' -ForegroundColor Yellow
  Write-Host '       Depois rode uma vez, pelo caminho completo, para fazer login:' -ForegroundColor Yellow
  Write-Host '       & "$env:USERPROFILE\.local\bin\claude.exe"' -ForegroundColor Yellow
  Write-Host ''
}

# WebView2: já vem no Windows 11; no 10 pode faltar.
if ($Command -ne 'webview2' -and -not (Get-WebView2Version)) {
  Write-Host 'aviso: WebView2 Runtime não detectado — a janela pode não abrir.' -ForegroundColor Yellow
  Write-Host '       Instale com: .\run.ps1 webview2' -ForegroundColor Yellow
  Write-Host ''
}

# A tag webkit2_41 é específica do Linux/GTK: no Windows não se usa nenhuma.
$app = '.\build\bin\nuevo_gui.exe'

switch ($Command) {
  'dev'      { & wails dev;         $ran = "wails dev" }
  'build'    { & wails build;       $ran = "wails build" }
  'nsis'     { & wails build -nsis; $ran = "wails build -nsis" }
  'webview2' { Install-WebView2 }
  'run'      {
    if (-not (Test-Path $app)) {
      throw "binário não encontrado em $app`n" +
            "  -> compile com '.\run.ps1 build', ou baixe o nuevo_gui.exe da" +
            " página de Releases e coloque em build\bin\"
    }
    & $app
    $ran = $app
  }
}

# $ran fica vazio quando nada externo rodou (webview2); sem essa guarda o script
# herdaria um $LASTEXITCODE velho e acusaria falha inexistente.
if ($ran -and $LASTEXITCODE -ne 0) { throw "'$ran' falhou com código $LASTEXITCODE" }
