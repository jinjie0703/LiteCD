package packager

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"LiteCD/config"
	"LiteCD/utils"
)

// Packager 打包器
type Packager struct {
	config *config.Config
	logger *utils.Logger
}

// NewPackager 创建新的打包器
func NewPackager(cfg *config.Config, logger *utils.Logger) *Packager {
	return &Packager{
		config: cfg,
		logger: logger,
	}
}

// Package 执行打包
func (p *Packager) Package(buildOutputPath string) (string, error) {
	p.logger.Info("开始打包: %s", p.config.Project.Name)

	// 检查构建输出目录
	if !utils.DirExists(buildOutputPath) {
		return "", fmt.Errorf("构建输出目录不存在: %s", buildOutputPath)
	}

	// 获取打包文件名
	packageName := utils.GetPackageName(p.config.Project.Name, p.config.Project.PackageFormat)

	// 获取项目根目录
	projectRoot, err := filepath.Abs(p.config.Project.Root)
	if err != nil {
		return "", fmt.Errorf("获取项目根目录失败: %w", err)
	}

	// 打包文件路径
	packagePath := filepath.Join(projectRoot, packageName)

	p.logger.Debug("打包格式: %s", p.config.Project.PackageFormat)
	p.logger.Debug("打包文件: %s", packagePath)

	// 根据格式选择打包方式
	var err2 error
	if p.config.Project.PackageFormat == "zip" {
		err2 = p.packageZip(buildOutputPath, packagePath)
	} else {
		err2 = p.packageTarGz(buildOutputPath, packagePath)
	}

	if err2 != nil {
		return "", err2
	}

	// 验证打包文件
	if !utils.FileExists(packagePath) {
		return "", fmt.Errorf("打包文件不存在: %s", packagePath)
	}

	// 获取文件大小
	fileInfo, err := os.Stat(packagePath)
	if err != nil {
		return "", fmt.Errorf("获取打包文件信息失败: %w", err)
	}

	p.logger.Success("打包完成，文件: %s (大小: %.2f MB)", packageName, float64(fileInfo.Size())/(1024*1024))

	return packagePath, nil
}

// packageTarGz 打包为 tar.gz
func (p *Packager) packageTarGz(sourceDir, targetPath string) error {
	p.logger.Info("创建 tar.gz 包: %s", filepath.Base(targetPath))

	// 创建目标文件
	targetFile, err := os.Create(targetPath)
	if err != nil {
		return fmt.Errorf("创建打包文件失败: %w", err)
	}
	defer targetFile.Close()

	// 创建 gzip 写入器
	gzipWriter := gzip.NewWriter(targetFile)
	defer gzipWriter.Close()

	// 创建 tar 写入器
	tarWriter := tar.NewWriter(gzipWriter)
	defer tarWriter.Close()

	// 遍历源目录
	err = filepath.Walk(sourceDir, func(filePath string, fileInfo os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 获取相对路径
		relPath, err := filepath.Rel(sourceDir, filePath)
		if err != nil {
			return err
		}

		// 规范化路径
		relPath = filepath.ToSlash(relPath)

		// 创建 tar 头
		header, err := tar.FileInfoHeader(fileInfo, "")
		if err != nil {
			return err
		}

		header.Name = relPath

		// 写入头
		if err := tarWriter.WriteHeader(header); err != nil {
			return err
		}

		// 如果是文件，写入内容
		if fileInfo.IsDir() {
			return nil
		}

		file, err := os.Open(filePath)
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = io.Copy(tarWriter, file)
		return err
	})

	if err != nil {
		return fmt.Errorf("打包失败: %w", err)
	}

	return nil
}

// packageZip 打包为 zip
func (p *Packager) packageZip(sourceDir, targetPath string) error {
	p.logger.Info("创建 zip 包: %s", filepath.Base(targetPath))

	// 创建 zip 文件
	zipFile, err := os.Create(targetPath)
	if err != nil {
		return fmt.Errorf("创建打包文件失败: %w", err)
	}
	defer zipFile.Close()

	// 创建 zip 写入器
	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	// 遍历源目录
	err = filepath.Walk(sourceDir, func(filePath string, fileInfo os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 获取相对路径
		relPath, err := filepath.Rel(sourceDir, filePath)
		if err != nil {
			return err
		}

		// 规范化路径
		relPath = filepath.ToSlash(relPath)

		// 如果是目录，添加末尾斜杠
		if fileInfo.IsDir() {
			relPath += "/"
		}

		// 创建 zip 头
		header, err := zip.FileInfoHeader(fileInfo)
		if err != nil {
			return err
		}

		header.Name = relPath

		// 创建 zip 文件条目
		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			return err
		}

		// 如果是文件，写入内容
		if fileInfo.IsDir() {
			return nil
		}

		file, err := os.Open(filePath)
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = io.Copy(writer, file)
		return err
	})

	if err != nil {
		return fmt.Errorf("打包失败: %w", err)
	}

	return nil
}

// ExtractPackage 解压打包文件
func (p *Packager) ExtractPackage(packagePath, targetDir string) error {
	p.logger.Info("解压打包文件: %s", filepath.Base(packagePath))

	// 创建目标目录
	if err := utils.CreateDir(targetDir); err != nil {
		return fmt.Errorf("创建目标目录失败: %w", err)
	}

	// 根据文件扩展名选择解压方式
	if strings.HasSuffix(packagePath, ".zip") {
		return p.extractZip(packagePath, targetDir)
	} else if strings.HasSuffix(packagePath, ".tar.gz") {
		return p.extractTarGz(packagePath, targetDir)
	}

	return fmt.Errorf("不支持的打包格式")
}

// extractTarGz 解压 tar.gz
func (p *Packager) extractTarGz(packagePath, targetDir string) error {
	file, err := os.Open(packagePath)
	if err != nil {
		return fmt.Errorf("打开打包文件失败: %w", err)
	}
	defer file.Close()

	gzipReader, err := gzip.NewReader(file)
	if err != nil {
		return fmt.Errorf("创建 gzip 读取器失败: %w", err)
	}
	defer gzipReader.Close()

	tarReader := tar.NewReader(gzipReader)

	for {
		header, err := tarReader.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("读取 tar 头失败: %w", err)
		}

		targetPath := filepath.Join(targetDir, header.Name)

		if header.Typeflag == tar.TypeDir {
			if err := os.MkdirAll(targetPath, os.FileMode(header.Mode)); err != nil {
				return fmt.Errorf("创建目录失败: %w", err)
			}
		} else {
			// 创建父目录
			if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
				return fmt.Errorf("创建目录失败: %w", err)
			}

			// 创建文件
			file, err := os.Create(targetPath)
			if err != nil {
				return fmt.Errorf("创建文件失败: %w", err)
			}

			if _, err := io.Copy(file, tarReader); err != nil {
				file.Close()
				return fmt.Errorf("写入文件失败: %w", err)
			}

			file.Close()

			// 设置文件权限
			if err := os.Chmod(targetPath, os.FileMode(header.Mode)); err != nil {
				return fmt.Errorf("设置文件权限失败: %w", err)
			}
		}
	}

	return nil
}

// extractZip 解压 zip
func (p *Packager) extractZip(packagePath, targetDir string) error {
	reader, err := zip.OpenReader(packagePath)
	if err != nil {
		return fmt.Errorf("打开 zip 文件失败: %w", err)
	}
	defer reader.Close()

	for _, file := range reader.File {
		targetPath := filepath.Join(targetDir, file.Name)

		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(targetPath, 0755); err != nil {
				return fmt.Errorf("创建目录失败: %w", err)
			}
		} else {
			// 创建父目录
			if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
				return fmt.Errorf("创建目录失败: %w", err)
			}

			// 打开 zip 文件
			rc, err := file.Open()
			if err != nil {
				return fmt.Errorf("打开 zip 文件条目失败: %w", err)
			}

			// 创建目标文件
			targetFile, err := os.Create(targetPath)
			if err != nil {
				rc.Close()
				return fmt.Errorf("创建文件失败: %w", err)
			}

			// 复制内容
			if _, err := io.Copy(targetFile, rc); err != nil {
				targetFile.Close()
				rc.Close()
				return fmt.Errorf("写入文件失败: %w", err)
			}

			targetFile.Close()
			rc.Close()
		}
	}

	return nil
}

// GetPackageSize 获取打包文件大小
func (p *Packager) GetPackageSize(packagePath string) (int64, error) {
	fileInfo, err := os.Stat(packagePath)
	if err != nil {
		return 0, fmt.Errorf("获取文件信息失败: %w", err)
	}

	return fileInfo.Size(), nil
}

