package image

import (
	"fmt"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

// ThumbnailGenerator 缩略图生成器
type ThumbnailGenerator struct {
	CacheDir  string // 缓存目录
	ThumbSize int    // 缩略图尺寸
	Quality   int    // JPEG 质量 (1-100)
}

// NewThumbnailGenerator 创建新的缩略图生成器
func NewThumbnailGenerator(cacheDir string, thumbSize int) *ThumbnailGenerator {
	return &ThumbnailGenerator{
		CacheDir:  cacheDir,
		ThumbSize: thumbSize,
		Quality:   90, // 默认质量
	}
}

// GenerateThumbnail 生成缩略图
func (tg *ThumbnailGenerator) GenerateThumbnail(imagePath string) (string, error) {
	// 检查缓存目录
	if err := os.MkdirAll(tg.CacheDir, 0755); err != nil {
		return "", fmt.Errorf("无法创建缓存目录: %v", err)
	}

	// 生成缓存文件名
	ext := strings.ToLower(filepath.Ext(imagePath))
	baseName := filepath.Base(imagePath)
	nameWithoutExt := strings.TrimSuffix(baseName, ext)
	cacheFileName := fmt.Sprintf("%s_%dx%d.jpg", nameWithoutExt, tg.ThumbSize, tg.ThumbSize)
	cachePath := filepath.Join(tg.CacheDir, cacheFileName)

	// 检查缓存是否存在
	if _, err := os.Stat(cachePath); err == nil {
		return cachePath, nil
	}

	// 打开原始图片
	file, err := os.Open(imagePath)
	if err != nil {
		return "", fmt.Errorf("无法打开图片文件: %v", err)
	}
	defer file.Close()

	// 解码图片
	img, format, err := image.Decode(file)
	if err != nil {
		return "", fmt.Errorf("无法解码图片: %v", err)
	}

	// 生成缩略图
	thumbnail := tg.resizeImage(img, tg.ThumbSize, tg.ThumbSize)

	// 保存缩略图
	thumbFile, err := os.Create(cachePath)
	if err != nil {
		return "", fmt.Errorf("无法创建缩略图文件: %v", err)
	}
	defer thumbFile.Close()

	// 根据原始格式保存（统一保存为 JPEG）
	var saveErr error
	switch strings.ToLower(format) {
	case "jpeg", "jpg":
		saveErr = jpeg.Encode(thumbFile, thumbnail, &jpeg.Options{Quality: tg.Quality})
	case "png":
		// PNG 转 JPEG
		saveErr = jpeg.Encode(thumbFile, thumbnail, &jpeg.Options{Quality: tg.Quality})
	case "gif":
		// GIF 转 JPEG
		saveErr = jpeg.Encode(thumbFile, thumbnail, &jpeg.Options{Quality: tg.Quality})
	default:
		// 默认转 JPEG
		saveErr = jpeg.Encode(thumbFile, thumbnail, &jpeg.Options{Quality: tg.Quality})
	}

	if saveErr != nil {
		os.Remove(cachePath) // 删除失败的文件
		return "", fmt.Errorf("无法保存缩略图: %v", saveErr)
	}

	return cachePath, nil
}

// resizeImage 调整图片尺寸（保持宽高比，居中裁剪）
func (tg *ThumbnailGenerator) resizeImage(src image.Image, width, height int) image.Image {
	srcBounds := src.Bounds()
	srcWidth := srcBounds.Dx()
	srcHeight := srcBounds.Dy()

	// 计算缩放比例
	scaleX := float64(width) / float64(srcWidth)
	scaleY := float64(height) / float64(srcHeight)
	scale := scaleX
	if scaleY < scaleX {
		scale = scaleY
	}

	// 计算新尺寸
	newWidth := int(float64(srcWidth) * scale)
	newHeight := int(float64(srcHeight) * scale)

	// 创建新图片
	dst := image.NewRGBA(image.Rect(0, 0, width, height))

	// 计算居中位置
	offsetX := (width - newWidth) / 2
	offsetY := (height - newHeight) / 2

	// 简单的最近邻缩放
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			// 计算源图片坐标
			srcX := int(float64(x-offsetX) / scale)
			srcY := int(float64(y-offsetY) / scale)

			// 边界检查
			if srcX >= 0 && srcX < srcWidth && srcY >= 0 && srcY < srcHeight {
				dst.Set(x, y, src.At(srcX, srcY))
			} else {
				// 超出边界时设置为白色
				dst.Set(x, y, image.White)
			}
		}
	}

	return dst
}

// GenerateThumbnailAsync 异步生成缩略图
func (tg *ThumbnailGenerator) GenerateThumbnailAsync(imagePath string, callback func(string, error)) {
	go func() {
		thumbnailPath, err := tg.GenerateThumbnail(imagePath)
		callback(thumbnailPath, err)
	}()
}

// LoadThumbnailAsImage 加载缩略图为 Fyne Image 对象
func (tg *ThumbnailGenerator) LoadThumbnailAsImage(thumbnailPath string) (*canvas.Image, error) {
	if thumbnailPath == "" {
		return nil, fmt.Errorf("缩略图路径为空")
	}

	// 检查文件是否存在
	if _, err := os.Stat(thumbnailPath); err != nil {
		return nil, fmt.Errorf("缩略图文件不存在: %v", err)
	}

	// 创建 Fyne 图片对象
	img := canvas.NewImageFromFile(thumbnailPath)
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSize(float32(tg.ThumbSize), float32(tg.ThumbSize)))

	return img, nil
}

// ClearCache 清空缩略图缓存
func (tg *ThumbnailGenerator) ClearCache() error {
	if tg.CacheDir == "" {
		return nil
	}

	// 删除缓存目录
	return os.RemoveAll(tg.CacheDir)
}

// GetCacheSize 获取缓存大小（字节）
func (tg *ThumbnailGenerator) GetCacheSize() (int64, error) {
	if tg.CacheDir == "" {
		return 0, nil
	}

	var size int64
	err := filepath.Walk(tg.CacheDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})

	return size, err
}

// CleanOldCache 清理超过指定天数的旧缓存
func (tg *ThumbnailGenerator) CleanOldCache(days int) error {
	if tg.CacheDir == "" {
		return nil
	}

	cutoffTime := time.Now().AddDate(0, 0, -days)

	return filepath.Walk(tg.CacheDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && info.ModTime().Before(cutoffTime) {
			return os.Remove(path)
		}
		return nil
	})
}
