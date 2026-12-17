$ErrorActionPreference = "Stop"

$RootDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$BackendDir = Join-Path $RootDir "backend"
$VenvDir = Join-Path $BackendDir ".venv"
$VenvPython = Join-Path $VenvDir "Scripts\python.exe"
$EnvFile = Join-Path $BackendDir ".env"
$EnvExample = Join-Path $BackendDir ".env.example"
$Url = "http://127.0.0.1:8000"
$HealthUrl = "$Url/api/health"

# 1. Crear entorno virtual e instalar dependencias si no existen
if (-not (Test-Path $VenvPython)) {
    Write-Host "Creando entorno virtual de Python..." -ForegroundColor Cyan
    python -m venv $VenvDir
    Write-Host "Instalando dependencias desde requirements.txt..." -ForegroundColor Cyan
    & $VenvPython -m pip install --upgrade pip -q
    & $VenvPython -m pip install -r (Join-Path $BackendDir "requirements.txt") -q
}

# 2. Crear .env desde .env.example si no existe
if (-not (Test-Path $EnvFile) -and (Test-Path $EnvExample)) {
    Copy-Item $EnvExample $EnvFile
    Write-Host "Se creo backend/.env a partir de .env.example" -ForegroundColor Yellow
}

Write-Host "Iniciando servidor Cat Explorer (FastAPI)..." -ForegroundColor Cyan

# 3. Iniciar Uvicorn en la carpeta backend
$serverProc = Start-Process -FilePath $VenvPython `
    -ArgumentList "-m uvicorn app.main:app --host 127.0.0.1 --port 8000" `
    -WorkingDirectory $BackendDir `
    -PassThru `
    -NoNewWindow

# 4. Esperar a que FastAPI responda antes de abrir Chrome
$ready = $false
for ($i = 0; $i -lt 60; $i++) {
    if ($serverProc.HasExited) {
        Write-Host "El servidor FastAPI se detuvo inesperadamente." -ForegroundColor Red
        exit 1
    }
    try {
        $resp = Invoke-WebRequest -Uri $HealthUrl -UseBasicParsing -TimeoutSec 2
        if ($resp.StatusCode -eq 200) {
            $ready = $true
            break
        }
    } catch {
        Start-Sleep -Milliseconds 300
    }
}

if (-not $ready) {
    Write-Host "El servidor tardo demasiado en responder." -ForegroundColor Yellow
} else {
    Write-Host "Servidor listo en $Url" -ForegroundColor Green
}

# 5. Abrir una pestana en Chrome (o el navegador predeterminado si Chrome no esta en PATH)
try {
    Start-Process "chrome.exe" -ArgumentList $Url
} catch {
    Start-Process $Url
}

Write-Host "Presiona Ctrl+C o cierra esta ventana para detener el servidor." -ForegroundColor DarkGray
Wait-Process -Id $serverProc.Id
