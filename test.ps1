# Тесты: полная проверка бэкенда с нуля — удаляем всё, поднимаем заново, прогоняем сквозные тесты.
# Внимание: база очищается, тестовые данные пропадут — после тестов их заново создаёт .\seed.ps1
# Запуск из корня проекта: powershell -ExecutionPolicy Bypass -File .\test.ps1

$root = $PSScriptRoot
$failed = @()

# step запускает шаг и запоминает, если он упал
function step($name, $dir, [scriptblock]$cmd) {
    Write-Host "`n=== $name" -ForegroundColor Cyan
    Push-Location $dir
    & $cmd
    if ($LASTEXITCODE -ne 0) { $script:failed += $name }
    Pop-Location
}

# настроек ещё нет — берём образец (на чистой копии проекта .env отсутствует)
if (-not (Test-Path "$root\backend\.env")) {
    Copy-Item "$root\backend\.env.example" "$root\backend\.env"
}

# удаляем контейнеры и базу вместе с данными
step 'docker compose down' "$root\backend" { docker compose down -v }

# собираем и поднимаем всё заново, миграции применяются к пустой базе
step 'docker compose up' "$root\backend" { docker compose up -d --build --wait }

# статический анализ всего бэкенда
step 'go vet' "$root\backend" { go vet ./... }

# сквозные тесты: настоящие HTTP-запросы к поднятому приложению
step 'go test' "$root\backend" { go test ./tests -count=1 -v }

# итог
if ($failed.Count -eq 0) {
    Write-Host "`nВсё прошло" -ForegroundColor Green
    exit 0
}
Write-Host "`nУпало: $($failed -join ', ')" -ForegroundColor Red
exit 1
