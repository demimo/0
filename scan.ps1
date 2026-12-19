param(
    [string]$RootPath    = ".",
    [string]$OutputFile  = "scan.txt",

    [string[]]$IncludePatterns = @("*.go"),

    [string[]]$ExcludeDirs  = @(
        ".git",
        "frontend",
        "backend\tests"
    ),
    [string[]]$ExcludeFiles = @()
)

$RootPath   = (Resolve-Path -LiteralPath $RootPath).Path
$OutputFile = [System.IO.Path]::GetFullPath($OutputFile)
$script:out = New-Object System.Collections.Generic.List[string]

# Исключение по имени ИЛИ по относительному пути от корня
function Test-Excluded {
    param(
        [string]$Name,
        [string]$RelativePath,
        [string[]]$Patterns
    )
    foreach ($p in $Patterns) {
        if ($p -match '[\\/]') {
            # паттерн с разделителем -> сравниваем с путём
            if ($RelativePath -like $p) { return $true }
        } else {
            # паттерн без разделителя -> сравниваем с именем
            if ($Name -like $p) { return $true }
        }
    }
    return $false
}

function Test-Included {
    param([string]$Name)
    foreach ($p in $IncludePatterns) {
        if ($Name -like $p) { return $true }
    }
    return $false
}

function Get-FilteredItems {
    param([string]$Path)
    Get-ChildItem -LiteralPath $Path -Force | Where-Object {
        $rel = $_.FullName.Substring($RootPath.Length).TrimStart('\','/')
        if ($_.PSIsContainer) {
            -not (Test-Excluded $_.Name $rel $ExcludeDirs)
        } else {
            (-not (Test-Excluded $_.Name $rel $ExcludeFiles)) -and (Test-Included $_.Name)
        }
    } | Sort-Object @{Expression={ -not $_.PSIsContainer }}, Name
}

function Write-Tree {
    param([string]$Path, [string]$Prefix = "")
    $items = @(Get-FilteredItems -Path $Path)
    for ($i = 0; $i -lt $items.Count; $i++) {
        $item   = $items[$i]
        $isLast = ($i -eq $items.Count - 1)
        $branch = if ($isLast) { "`-- " } else { "|-- " }
        $suffix = if ($item.PSIsContainer) { "\" } else { "" }
        $script:out.Add("$Prefix$branch$($item.Name)$suffix")
        if ($item.PSIsContainer) {
            $newPrefix = $Prefix + $(if ($isLast) { "    " } else { "|   " })
            Write-Tree -Path $item.FullName -Prefix $newPrefix
        }
    }
}

function Read-FileText {
    param([string]$FilePath)
    $bytes = [System.IO.File]::ReadAllBytes($FilePath)

    if ($bytes.Length -ge 3 -and $bytes[0] -eq 0xEF -and $bytes[1] -eq 0xBB -and $bytes[2] -eq 0xBF) {
        return [System.Text.Encoding]::UTF8.GetString($bytes, 3, $bytes.Length - 3)
    }
    if ($bytes.Length -ge 2 -and $bytes[0] -eq 0xFF -and $bytes[1] -eq 0xFE) {
        return [System.Text.Encoding]::Unicode.GetString($bytes, 2, $bytes.Length - 2)
    }
    if ($bytes.Length -ge 2 -and $bytes[0] -eq 0xFE -and $bytes[1] -eq 0xFF) {
        return [System.Text.Encoding]::BigEndianUnicode.GetString($bytes, 2, $bytes.Length - 2)
    }

    try {
        $utf8Strict = New-Object System.Text.UTF8Encoding($false, $true)
        return $utf8Strict.GetString($bytes)
    } catch {
        return [System.Text.Encoding]::GetEncoding(1251).GetString($bytes)
    }
}

function Write-Contents {
    param([string]$Path)
    foreach ($item in (Get-FilteredItems -Path $Path)) {
        if ($item.PSIsContainer) {
            Write-Contents -Path $item.FullName
            continue
        }
        $script:out.Add("")
        $script:out.Add(("=" * 70))
        $script:out.Add("FILE: $($item.FullName)")
        $script:out.Add("SIZE: $($item.Length) bytes")
        $script:out.Add(("=" * 70))
        try {
            $script:out.Add((Read-FileText -FilePath $item.FullName))
        } catch {
            $script:out.Add("[read error: $($_.Exception.Message)]")
        }
    }
}

$script:out.Add("=== 1. TREE ===")
$script:out.Add("$RootPath\")
Write-Tree -Path $RootPath
$script:out.Add("")
$script:out.Add("=== 2-3. FILES: PATH AND CONTENT ===")
Write-Contents -Path $RootPath

$script:out | Out-File -FilePath $OutputFile -Encoding UTF8 -Force
Write-Host "Done. Result saved to: $OutputFile"