# Linux 版本打包说明

由于 Fyne 框架依赖 OpenGL 和 C 库，在 Windows 上无法直接交叉编译 Linux 版本。请在 Linux 系统上进行编译。

## 方法1：在 Linux 系统上直接编译（推荐）

### 环境准备

1. **安装 Go 1.21+**
```bash
# Ubuntu/Debian
sudo apt-get update
sudo apt-get install golang-go

# 或使用 snap
sudo snap install go --classic
```

2. **安装图形库依赖**
```bash
# Ubuntu/Debian
sudo apt-get install build-essential libgl1-mesa-dev xorg-dev

# Fedora/CentOS
sudo yum install gcc libX11-devel libXcursor-devel libXrandr-devel mesa-libGL-devel
```

### 编译步骤

1. **克隆或上传项目到 Linux 服务器**
```bash
# 如果使用 git
git clone <your-repo-url>
cd fyne-folder

# 或直接上传项目文件
```

2. **安装依赖**
```bash
go mod tidy
```

3. **编译 Linux 版本**
```bash
# 方式1：使用脚本
chmod +x build_linux.sh
./build_linux.sh

# 方式2：手动编译
go build -o bin/renamer-linux ./cmd/renamer
```

4. **运行程序**
```bash
chmod +x bin/renamer-linux
./bin/renamer-linux
```

## 方法2：使用 Docker 交叉编译

如果必须在 Windows 上编译 Linux 版本，可以使用 Docker。

### 创建 Dockerfile

在项目根目录创建 `Dockerfile`：

```dockerfile
FROM golang:1.21

# 安装图形库依赖
RUN apt-get update && apt-get install -y \
    build-essential \
    libgl1-mesa-dev \
    xorg-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY . .

RUN go mod download
RUN go build -o bin/renamer-linux ./cmd/renamer

# 使用精简的运行时镜像
FROM ubuntu:latest

RUN apt-get update && apt-get install -y \
    libgl1-mesa-glx \
    x11-apps \
    && rm -rf /var/lib/apt/lists/*

COPY --from=0 /app/bin/renamer-linux /usr/local/bin/renamer-linux

CMD ["renamer-linux"]
```

### 编译步骤

```bash
# 构建 Docker 镜像
docker build -t renamer-linux .

# 运行容器
docker run -it --rm \
  -e DISPLAY=$DISPLAY \
  -v /tmp/.X11-unix:/tmp/.X11-unix \
  renamer-linux

# 或直接提取编译好的文件
docker run --rm -v $(pwd)/bin:/output renamer-linux cp /usr/local/bin/renamer-linux /output/
```

## 方法3：使用 fyne-cross

```bash
# 安装 fyne-cross
go install github.com/fyne-io/fyne-cross@latest

# 编译 Linux 版本
fyne-cross linux -icon assets/icon.png -name Renamer
```

## 常见问题

### 1. 缺少 OpenGL 库
```
错误: libGL.so.1: cannot open shared object file
解决: sudo apt-get install libgl1-mesa-glx
```

### 2. 权限问题
```
chmod +x bin/renamer-linux
```

### 3. 显示问题
```
# 如果无法显示，设置 X11 转发
export DISPLAY=:0
```

## 打包发布

编译完成后，可以创建一个压缩包：

```bash
tar -czf renamer-linux-amd64.tar.gz bin/renamer-linux
```

## 系统要求

- Linux 内核 3.2+
- OpenGL 2.0+
- X11 或 Wayland 桌面环境
- 2GB+ 内存
- 支持图形界面的 Linux 发行版

