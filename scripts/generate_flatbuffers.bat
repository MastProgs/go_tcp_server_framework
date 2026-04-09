@echo off
REM AI-NOTE-OWNER: FlatBuffers code generation script (CMD batch, Windows).
REM Requires flatc in PATH.
REM Usage: scripts\generate_flatbuffers.bat
REM
REM AI-NOTE-OWNER: .fbs files have no namespace declaration,
REM so output goes directly into the target directory.
REM Go: --go-namespace generated sets the Go package name.
REM Dart: flatc outputs {schema}_generated.dart directly.
REM       Wrapper files (envelope.dart etc.) re-export generated code.
REM
REM AI-NOTE-OWNER: Must use 'where /q' for flatc detection.
REM 'where flatc >NUL 2>NUL' is a CMD bug that always sets errorlevel=0.
REM
REM AI-NOTE-OWNER: 'call' before flatc ensures control returns
REM even when flatc is a .bat wrapper rather than an .exe.
REM
REM AI-NOTE-OWNER: This file must be pure ASCII.
REM UTF-8 Korean in .bat causes CMD to misparse line boundaries
REM (CP949 reads UTF-8 multi-byte sequences as different characters).

setlocal enabledelayedexpansion

REM Project root = parent of scripts\ directory
set "PROJECT_ROOT=%~dp0.."

REM Check flatc exists
where /q flatc
if %errorlevel% neq 0 (
    echo [ERROR] flatc not found in PATH. Install FlatBuffers compiler.
    exit /b 1
)

echo === FlatBuffers codegen start ===

REM --- 1. Common schema (envelope.fbs) --- Go + Dart
set "COMMON_SCHEMA_DIR=%PROJECT_ROOT%\server\schemas\common"
set "COMMON_GO_OUT=%COMMON_SCHEMA_DIR%\generated"
set "COMMON_DART_OUT=%PROJECT_ROOT%\dummy_client\lib\schemas\common"

echo [common] envelope.fbs -- Go
if not exist "%COMMON_GO_OUT%" mkdir "%COMMON_GO_OUT%"
call flatc --go --go-namespace generated -o "%COMMON_GO_OUT%" "%COMMON_SCHEMA_DIR%\envelope.fbs"
if !errorlevel! neq 0 (
    echo [ERROR] common schema Go codegen failed
    exit /b 1
)

echo [common] envelope.fbs -- Dart
if not exist "%COMMON_DART_OUT%" mkdir "%COMMON_DART_OUT%"
call flatc --dart -o "%COMMON_DART_OUT%" "%COMMON_SCHEMA_DIR%\envelope.fbs"
if !errorlevel! neq 0 (
    echo [ERROR] common schema Dart codegen failed
    exit /b 1
)

REM --- 2. Per-app schemas --- Go + Dart
REM AI-NOTE-OWNER: CMD 'for %%F in ("path\*.fbs")' iterates once with
REM the literal wildcard string when no .fbs files match.
REM The 'if exist' guard skips that phantom iteration,
REM equivalent to bash's '[ -f "$FBS_FILE" ] || continue'.
set "APPS_DIR=%PROJECT_ROOT%\server\apps"

for /d %%A in ("%APPS_DIR%\*") do (
    set "APP_NAME=%%~nxA"
    set "SCHEMA_DIR=%%A\schemas"

    if exist "!SCHEMA_DIR!" (
        for %%F in ("!SCHEMA_DIR!\*.fbs") do (
            if exist "%%~F" (
                set "FBS_NAME=%%~nxF"
                set "GO_OUT=!SCHEMA_DIR!\generated"
                set "DART_OUT=%PROJECT_ROOT%\dummy_client\lib\schemas\!APP_NAME!"

                echo [!APP_NAME!] !FBS_NAME! -- Go
                if not exist "!GO_OUT!" mkdir "!GO_OUT!"
                call flatc --go --go-namespace generated -o "!GO_OUT!" "%%F"
                if !errorlevel! neq 0 (
                    echo [ERROR] !APP_NAME! !FBS_NAME! Go codegen failed
                    exit /b 1
                )

                echo [!APP_NAME!] !FBS_NAME! -- Dart
                if not exist "!DART_OUT!" mkdir "!DART_OUT!"
                call flatc --dart -o "!DART_OUT!" "%%F"
                if !errorlevel! neq 0 (
                    echo [ERROR] !APP_NAME! !FBS_NAME! Dart codegen failed
                    exit /b 1
                )
            )
        )
    )
)

echo === FlatBuffers codegen complete ===
endlocal
