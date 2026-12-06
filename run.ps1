# Запуск проекта: бэкенд и база в Docker, фронтенд в Chrome.
# Запуск из корня проекта: powershell -ExecutionPolicy Bypass -File .\run.ps1
# Остановить: закрыть Chrome / Ctrl+C, затем бэкенд — cd backend; docker compose down
# Другие скрипты: .\test.ps1 — тесты, .\seed.ps1 — тестовые данные

$root = $PSScriptRoot

# поднимаем бэкенд и базу, ждём, пока будут готовы; данные базы сохраняются между запусками
Write-Host "`n=== бэкенд" -ForegroundColor Cyan
Push-Location "$root\backend"
docker compose up -d --build --wait
$ok = $LASTEXITCODE -eq 0
Pop-Location
if (-not $ok) {
    Write-Host "`nБэкенд не запустился. Запущен ли Docker Desktop?" -ForegroundColor Red
    exit 1
}
Write-Host "бэкенд работает: http://localhost:8080" -ForegroundColor Green

# запускаем фронтенд; порт 3000 обязателен — бэкенд принимает запросы только с него
Write-Host "`n=== фронтенд" -ForegroundColor Cyan
Push-Location "$root\frontend"
flutter run -d chrome --web-port 3000
Pop-Location
