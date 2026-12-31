@echo off
rem Abre o Herbus no Windows.
rem
rem   iniciar.bat          usa o Go; sem ele, o programa compilado ou o Docker
rem   iniciar.bat docker   usa o Docker
chcp 65001 >nul
title Herbus
rem Os resultados ficam nesta pasta.
cd /d "%~dp0"

if /i "%~1"=="docker" goto docker
if not "%~1"=="" goto uso
where go >nul 2>nul
if not errorlevel 1 goto go
if exist herbus.exe goto abrir
where docker >nul 2>nul
if not errorlevel 1 goto docker
echo Instale o Go (https://go.dev/dl) ou o Docker para abrir o Herbus.
goto fim

:go
echo Preparando o Herbus...
go build -o herbus.exe .
if errorlevel 1 goto falhou
:abrir
herbus.exe
if errorlevel 1 goto falhou
exit /b 0

:docker
docker info >nul 2>nul
if errorlevel 1 goto semdocker
echo Preparando o Herbus no Docker. A primeira vez demora mais...
docker compose -f compose.yaml -f compose.windows.yaml build --quiet
if errorlevel 1 goto falhou
docker compose -f compose.yaml -f compose.windows.yaml run --rm herbus
if errorlevel 1 goto falhou
exit /b 0

:semdocker
echo Instale ou abra o Docker Desktop e tente de novo.
goto fim

:uso
echo Use: iniciar.bat ou iniciar.bat docker
goto fim

:falhou
echo O Herbus parou com um erro.
:fim
pause
exit /b 1
