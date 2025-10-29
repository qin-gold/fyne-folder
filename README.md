# Fyne 跨平台批量重命名工具

一个使用 Go + Fyne 框架开发的跨平台（Windows/Linux）批量重命名 GUI 工具，支持四步交互流程、照片预览、领导信息标记、备份与冲突处理。

## 主要功能

- **四步交互流程**：选择文件夹 → 填写信息 → 选择主要领导 → 预览与重命名
- **照片预览**：步骤 3 中支持缩略图预览，方便准确选择包含主要领导的照片
- **智能命名**：根据日期、主题、类型、地点、作者等信息自动生成规范的文件名
- **领导信息标记**：可标记包含主要领导的照片，在文件名中包含领导姓名
- **备份与日志**：支持创建备份副本，生成重命名日志便于回滚
- **冲突处理**：自动处理同名文件，追加序号避免覆盖

## 命名规则

- **基本格式**：`YYYY-MM-DD_主题_类型_地点_作者_序号.扩展名`
- **包含领导**：`YYYY-MM-DD_主题_类型_地点_领导姓名_作者_序号.扩展名`
- **序号格式**：3 位补零（如 `001`、`002`）

## 环境依赖

在开始之前，请确保安装以下依赖 [[memory:2113508]]：

### 必需依赖
- **Go 1.21+**：下载并安装 [Go](https://golang.org/dl/)
- **C 编译器**：
  - Windows：安装 [MSYS2](https://www.msys2.org/) 或 TDM-GCC
  - Linux：`sudo apt install build-essential libgl1-mesa-dev xorg-dev`（Ubuntu/Debian）
- **Fyne CLI**：`go install fyne.io/fyne/v2/cmd/fyne@latest`

### 可选依赖（用于跨平台构建）
- **fyne-cross**：`go install github.com/fyne-io/fyne-cross@latest`
- **Docker**：用于跨平台构建（Windows 推荐 Docker Desktop）

## 安装与运行

### 克隆项目
```bash
git clone <your-repo-url>
cd fyne-folder
```

### 安装依赖
```bash
go mod tidy
```

### 直接运行
```bash
go run ./cmd/renamer
```

## 构建与打包

### 标准构建（当前平台）
```bash
go build -o bin/renamer ./cmd/renamer
```

### Fyne 打包（包含图标与资源）
```bash
# Windows
fyne package --os windows --icon assets/icon.png --name "Renamer" --app-id com.example.renamer

# Linux
fyne package --os linux --icon assets/icon.png --name "Renamer" --app-id com.example.renamer
```

### 跨平台构建（推荐）
```bash
# 使用 fyne-cross + Docker
fyne-cross windows -icon assets/icon.png -name Renamer
fyne-cross linux -icon assets/icon.png -name Renamer
```

产物将位于 `fyne-cross/bin/<target>/` 目录。

## 使用说明

### 步骤 1：选择文件夹
- 点击"选择包含图片的文件夹"按钮
- 选择包含需要重命名的图片文件夹
- 工具会自动扫描支持的图片格式

### 步骤 2：填写信息
- **日期**：选择或输入日期（默认今天）
- **主题**：输入活动主题（如：防火演练）
- **类型**：选择文件类型（照片/视频/音频/文档/其它）
- **地点**：输入地点（如：岳阳市）
- **作者**：输入作者姓名
- **包含主要领导信息**：勾选后进入步骤 3

### 步骤 3：选择主要领导（含照片预览）
- 输入主要领导姓名
- 在缩略图网格中勾选包含该领导的照片
- 支持异步加载缩略图，避免界面卡顿

### 步骤 4：预览与重命名
- 查看新旧文件名对照表
- 可选择"创建备份副本"
- 确认无误后执行重命名操作

## 支持的文件格式

- 图片：`.jpg`、`.jpeg`、`.png`、`.bmp`、`.gif`、`.tiff`
- 视频：`.mp4`、`.avi`、`.mov`、`.mkv`
- 音频：`.mp3`、`.wav`、`.flac`
- 文档：`.pdf`、`.doc`、`.docx`、`.txt`

## 冲突处理与备份

- **同名冲突**：自动追加 `_1`、`_2` 等后缀
- **备份功能**：原文件复制到 `backup/YYYYMMDD_HHMMSS/` 目录
- **操作日志**：生成 `rename_log.json` 记录所有重命名操作
- **错误处理**：部分失败时继续处理其他文件，记录错误信息

## 平台注意事项

### Windows
- 确保安装 MSYS2 或可用的 C 编译器
- 路径分隔符自动处理，无需手动调整

### Linux
- 确认 OpenGL 驱动与 X 相关依赖齐全
- Wayland 桌面环境建议安装 XWayland
- 确保对目标文件夹有读写权限

## 项目结构

```
fyne-folder/
├── cmd/renamer/main.go          # 应用入口
├── internal/
│   ├── ui/
│   │   ├── app.go               # 应用初始化
│   │   └── pages/               # 四步骤页面
│   ├── state/state.go           # 全局状态管理
│   ├── fs/scan.go               # 文件扫描与过滤
│   ├── image/thumbnail.go       # 图片缩略图生成
│   └── rename/                  # 重命名相关功能
├── assets/icon.png              # 应用图标
├── go.mod
├── go.sum
├── .gitignore
└── README.md
```

## 开发与贡献

1. Fork 项目
2. 创建功能分支：`git checkout -b feature/AmazingFeature`
3. 提交更改：`git commit -m 'Add some AmazingFeature'`
4. 推送分支：`git push origin feature/AmazingFeature`
5. 提交 Pull Request

## 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 更新日志

### v0.1.0（已实现）
- ✅ 基础四步交互流程
- ✅ 照片缩略图预览
- ✅ 智能文件命名
- ✅ 备份与日志功能
- ✅ 跨平台支持（Windows/Linux）
- ✅ 全局状态管理
- ✅ 文件扫描与过滤
- ✅ 冲突处理与重命名日志
- ✅ 异步缩略图加载
- ✅ 表单验证与错误处理

## 当前状态

项目已完成核心功能实现，包括：

1. **完整的四步骤UI界面**：选择文件夹 → 填写信息 → 选择主要领导 → 预览与重命名
2. **照片预览功能**：步骤3支持缩略图预览，方便准确选择包含主要领导的照片
3. **智能命名系统**：根据表单信息自动生成规范的文件名
4. **备份与日志**：支持创建备份副本，生成详细的重命名日志
5. **跨平台支持**：使用 Fyne 框架，支持 Windows 和 Linux

## 构建说明

由于 Windows 环境缺少 C 编译器，建议使用以下方式构建：

### 方法1：安装 MSYS2（推荐）
1. 下载并安装 [MSYS2](https://www.msys2.org/)
2. 在 MSYS2 终端中运行：
   ```bash
   pacman -S mingw-w64-x86_64-gcc
   go build -o bin/renamer.exe ./cmd/renamer
   ```

### 方法2：使用 Fyne 打包
```bash
# 安装 Fyne CLI
go install fyne.io/fyne/v2/cmd/fyne@latest

# 打包应用（需要 C 编译器）
fyne package --os windows --icon assets/icon.png --name "Renamer" --app-id com.example.renamer
```

### 方法3：使用 fyne-cross（推荐用于跨平台构建）
```bash
# 安装 fyne-cross
go install github.com/fyne-io/fyne-cross@latest

# 跨平台构建（需要 Docker）
fyne-cross windows -icon assets/icon.png -name Renamer
fyne-cross linux -icon assets/icon.png -name Renamer
```

### 常见问题（FAQ）

- 打包报错 `flag provided but not defined: -appID`
  - 说明：CLI 参数应为 `--app-id`（中横线小写），不是 `-appID`。
  - 修正示例：`fyne package --os linux --icon assets/icon.png --name "Renamer" --app-id com.example.renamer`
- Windows 构建报 `go-gl` 或 OpenGL 相关错误
  - 说明：缺少 C 编译器/图形依赖。
  - 解决：安装 MSYS2 并安装 `mingw-w64-x86_64-gcc`；或在 Linux 安装 `libgl1-mesa-dev xorg-dev`。
- 查看 Fyne CLI 版本
  - `fyne version`；升级：`go install fyne.io/fyne/v2/cmd/fyne@latest`
