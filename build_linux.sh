#!/bin/bash

echo "正在编译 Linux 版本..."

# 编译Linux版本（在Linux系统上运行）
go build -o bin/renamer-linux ./cmd/renamer

if [ $? -eq 0 ]; then
    echo "编译成功！"
    echo "Linux可执行文件位于: bin/renamer-linux"
    echo ""
    echo "使用方法："
    echo "1. 赋予执行权限: chmod +x bin/renamer-linux"
    echo "2. 运行程序: ./bin/renamer-linux"
else
    echo "编译失败！"
    exit 1
fi

