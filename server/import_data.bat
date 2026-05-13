@echo off
cd /d "%~dp0"
go run cmd/import_movielens/main.go
pause
