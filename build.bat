@echo off
echo ========================================
echo    批量重命名工具 - Windows版本编译
echo ========================================
echo.

echo 正在编译应用...

REM 编译为Windows GUI程序，不显示命令行窗口
go build -ldflags "-H=windowsgui" -o bin/renamer.exe ./cmd/renamer

if %errorlevel% equ 0 (
    echo.
    echo [成功] 编译成功！
    echo 可执行文件位于: bin\renamer.exe
    echo.
    echo 提示：
    echo - Linux版本编译请查看 BUILD_LINUX.md
    echo - 需要在Linux系统上进行编译
) else (
    echo.
    echo [失败] 编译失败！
    echo 请检查错误信息
)

echo.
pause

