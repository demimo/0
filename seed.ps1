# Тестовые данные: поднимает бэкенд и заполняет его пользователями, компаниями,
# задачами и сообщениями (программа backend/cmd/seed).
# Пользователи: user1 … user50, пароль у всех password123.
#
# Запуск из корня проекта:
#   powershell -ExecutionPolicy Bypass -File .\seed.ps1            — добавить данные к тем, что есть
#   powershell -ExecutionPolicy Bypass -File .\seed.ps1 -Clean     — сначала очистить базу
#   powershell -ExecutionPolicy Bypass -File .\seed.ps1 -users 100 -tasks 500   — свои объёмы
# Все флаги объёмов — в backend/cmd/seed/main.go.

param(
    [switch]$Clean, # очистить базу перед заполнением
    [Parameter(ValueFromRemainingArguments)] $SeedArgs # остальное передаётся программе как есть
)

$root = $PSScriptRoot

# настроек ещё нет — берём образец (на чистой копии проекта .env отсутствует)
if (-not (Test-Path "$root\backend\.env")) {
    Copy-Item "$root\backend\.env.example" "$root\backend\.env"
}

Push-Location "$root\backend"

# просят чистую базу — удаляем контейнеры вместе с данными
if ($Clean) {
    Write-Host "`n=== очистка базы" -ForegroundColor Cyan
    docker compose down -v
}

# поднимаем бэкенд и ждём, пока будет готов
Write-Host "`n=== бэкенд" -ForegroundColor Cyan
docker compose up -d --build --wait
if ($LASTEXITCODE -ne 0) {
    Pop-Location
    Write-Host "`nБэкенд не запустился. Запущен ли Docker Desktop?" -ForegroundColor Red
    exit 1
}

# заполняем данными
Write-Host "`n=== тестовые данные" -ForegroundColor Cyan
go run ./cmd/seed @SeedArgs
$ok = $LASTEXITCODE -eq 0
Pop-Location

if (-not $ok) {
    Write-Host "`nНе удалось создать тестовые данные" -ForegroundColor Red
    exit 1
}
Write-Host "`nГотово: запустите .\run.ps1 и войдите как user1 / password123" -ForegroundColor Green
