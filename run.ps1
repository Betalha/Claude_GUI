<#
.SYNOPSIS
  Helper para rodar o Nuevo GUI no Windows.

.EXAMPLE
  .\run.ps1 dev     # desenvolvimento com hot reload
  .\run.ps1 build   # compila em build\bin\nuevo_gui.exe
  .\run.ps1 nsis    # compila + gera o instalador
  .\run.ps1         # executa o app já compilado
#>
param(
  [ValidateSet('dev', 'build', 'nsis', 'run')]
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

# ---- preflight ----
# Falhar aqui, com mensagem, em vez de morrer no meio do build.

# Toolchain só é exigido para compilar. Rodar um .exe já pronto não precisa de
# Go, Node nem Wails — é o caso de quem baixou o binário de uma release.
if ($Command -ne 'run') {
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

if (-not (Get-Command claude -ErrorAction SilentlyContinue)) {
  Write-Host 'aviso: Claude CLI não encontrado no PATH.' -ForegroundColor Yellow
  Write-Host '       O app procura em outros locais, mas se não achar, instale com:' -ForegroundColor Yellow
  Write-Host '       irm https://claude.ai/install.ps1 | iex' -ForegroundColor Yellow
  Write-Host ''
}

# WebView2: já vem no Windows 11; no 10 pode faltar.
$webview2 = Get-ItemProperty -ErrorAction SilentlyContinue `
  'HKLM:\SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}'
if (-not $webview2) {
  Write-Host 'aviso: WebView2 Runtime não detectado — a janela pode não abrir.' -ForegroundColor Yellow
  Write-Host '       Instale com: winget install Microsoft.EdgeWebView2Runtime' -ForegroundColor Yellow
  Write-Host ''
}

# A tag webkit2_41 é específica do Linux/GTK: no Windows não se usa nenhuma.
$app = '.\build\bin\nuevo_gui.exe'

switch ($Command) {
  'dev'   { & wails dev;         $ran = "wails dev" }
  'build' { & wails build;       $ran = "wails build" }
  'nsis'  { & wails build -nsis; $ran = "wails build -nsis" }
  'run'   {
    if (-not (Test-Path $app)) {
      throw "binário não encontrado em $app`n" +
            "  -> compile com '.\run.ps1 build', ou baixe o nuevo_gui.exe da" +
            " página de Releases e coloque em build\bin\"
    }
    & $app
    $ran = $app
  }
}

if ($LASTEXITCODE -ne 0) { throw "'$ran' falhou com código $LASTEXITCODE" }
