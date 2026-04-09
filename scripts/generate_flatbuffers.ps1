# AI-NOTE-OWNER: FlatBuffers 코드 생성 스크립트 (PowerShell, 기본).
# flatc가 PATH에 있어야 한다.
# 사용법: powershell -File scripts/generate_flatbuffers.ps1
#
# AI-NOTE-OWNER: .fbs에 namespace를 쓰지 않으므로, 출력 디렉토리에 바로 파일이 생성된다.
# Go: --go-namespace generated 옵션으로 package명을 맞춘다.
# Dart: flatc가 {schema}_generated.dart를 직접 출력한다.
#       래퍼 파일(envelope.dart 등)이 생성물을 re-export하므로 import 경로가 유지된다.

$ErrorActionPreference = "Stop"

$projectRoot = Split-Path -Parent (Split-Path -Parent $MyInvocation.MyCommand.Path)

# flatc 존재 확인
if (-not (Get-Command flatc -ErrorAction SilentlyContinue)) {
    Write-Error "flatc가 PATH에 없습니다. FlatBuffers 컴파일러를 설치하세요."
    exit 1
}

Write-Host "=== FlatBuffers 코드 생성 시작 ==="

# 1. 공통 스키마 (envelope.fbs)
$commonSchemaDir = Join-Path $projectRoot "server/schemas/common"
$commonGoOut = Join-Path $commonSchemaDir "generated"
$commonDartOut = Join-Path $projectRoot "dummy_client/lib/schemas/common"

Write-Host "[공통] envelope.fbs -> Go ($commonGoOut)"
New-Item -ItemType Directory -Force -Path $commonGoOut | Out-Null
flatc --go --go-namespace generated -o $commonGoOut (Join-Path $commonSchemaDir "envelope.fbs")

Write-Host "[공통] envelope.fbs -> Dart ($commonDartOut)"
New-Item -ItemType Directory -Force -Path $commonDartOut | Out-Null
flatc --dart -o $commonDartOut (Join-Path $commonSchemaDir "envelope.fbs")

# 2. 앱별 스키마
$appsDir = Join-Path $projectRoot "server/apps"
$appDirs = Get-ChildItem -Path $appsDir -Directory

foreach ($appDir in $appDirs) {
    $appName = $appDir.Name
    $schemaDir = Join-Path $appDir.FullName "schemas"

    if (-not (Test-Path $schemaDir)) {
        continue
    }

    $fbsFiles = Get-ChildItem -Path $schemaDir -Filter "*.fbs" -File
    foreach ($fbsFile in $fbsFiles) {
        $goOut = Join-Path $schemaDir "generated"
        $dartOut = Join-Path $projectRoot "dummy_client/lib/schemas/$appName"

        Write-Host "[$appName] $($fbsFile.Name) -> Go ($goOut)"
        New-Item -ItemType Directory -Force -Path $goOut | Out-Null
        flatc --go --go-namespace generated -o $goOut $fbsFile.FullName

        Write-Host "[$appName] $($fbsFile.Name) -> Dart ($dartOut)"
        New-Item -ItemType Directory -Force -Path $dartOut | Out-Null
        flatc --dart -o $dartOut $fbsFile.FullName
    }
}

Write-Host "=== FlatBuffers 코드 생성 완료 ==="
