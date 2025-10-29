@echo off
echo 正在编译 Linux 版本...

REM 设置Linux编译环境
set CGO_ENABLED=0
set GOOS=linux
set GOARCH=amd64

REM 编译Linux版本
go build -o bin/renamer-linux ./cmd/renamer

if %errorlevel% equ 0 (
    echo 编译成功！
    echo Linux可执行文件位于: bin\renamer-linux
    echo.
    echo 使用方法：
    echo 1. 上传到Linux服务器: scp bin\renamer-linux user@server:/path/to/
    echo 2. 赋予执行权限: chmod +x renamer-linux
    echo 3. 运行程序: ./renamer-linux
) else (
    echo 编译失败！
)

pause

