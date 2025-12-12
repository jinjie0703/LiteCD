package utils

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Logger 日志记录器
type Logger struct {
	verbose bool
}

// NewLogger 创建新的日志记录器
func NewLogger(verbose bool) *Logger {
	return &Logger{verbose: verbose}
}

// Info 记录信息日志
func (l *Logger) Info(format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("[%s] [INFO] %s\n", timestamp, fmt.Sprintf(format, args...))
}

// Error 记录错误日志
func (l *Logger) Error(format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("[%s] [ERROR] %s\n", timestamp, fmt.Sprintf(format, args...))
}

// Debug 记录调试日志
func (l *Logger) Debug(format string, args ...interface{}) {
	if l.verbose {
		timestamp := time.Now().Format("2006-01-02 15:04:05")
		fmt.Printf("[%s] [DEBUG] %s\n", timestamp, fmt.Sprintf(format, args...))
	}
}

// Success 记录成功日志
func (l *Logger) Success(format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	fmt.Printf("[%s] [SUCCESS] %s\n", timestamp, fmt.Sprintf(format, args...))
}

// ExecuteCommand 执行命令
func ExecuteCommand(command string, args []string, workDir string, logger *Logger) error {
	logger.Debug("执行命令: %s %s", command, strings.Join(args, " "))

	cmd := exec.Command(command, args...)
	cmd.Dir = workDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("命令执行失败: %w", err)
	}

	return nil
}

// ExecuteCommandWithOutput 执行命令并获取输出
func ExecuteCommandWithOutput(command string, args []string, workDir string, logger *Logger) (string, error) {
	logger.Debug("执行命令: %s %s", command, strings.Join(args, " "))

	cmd := exec.Command(command, args...)
	cmd.Dir = workDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("命令执行失败: %w", err)
	}

	return string(output), nil
}

// FileExists 检查文件是否存在
func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// DirExists 检查目录是否存在
func DirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// CreateDir 创建目录
func CreateDir(path string) error {
	return os.MkdirAll(path, 0755)
}

// RemoveDir 删除目录
func RemoveDir(path string) error {
	return os.RemoveAll(path)
}

// CopyFile 复制文件
func CopyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}

	return os.WriteFile(dst, data, 0644)
}

// GetShell 获取当前系统的 shell
func GetShell() string {
	if runtime.GOOS == "windows" {
		return "powershell"
	}
	return "bash"
}

// ParseServerAddress 解析服务器地址 (user@host)
func ParseServerAddress(address string) (user, host string, err error) {
	parts := strings.Split(address, "@")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("无效的服务器地址格式，应为 user@host")
	}
	return parts[0], parts[1], nil
}

// GetTimestamp 获取时间戳字符串
func GetTimestamp() string {
	return time.Now().Format("20060102_150405")
}

// GetPackageName 获取打包文件名
func GetPackageName(projectName string, format string) string {
	timestamp := GetTimestamp()
	if format == "zip" {
		return fmt.Sprintf("%s_%s.zip", projectName, timestamp)
	}
	return fmt.Sprintf("%s_%s.tar.gz", projectName, timestamp)
}

// GetRelativePath 获取相对路径
func GetRelativePath(basePath, targetPath string) (string, error) {
	return filepath.Rel(basePath, targetPath)
}

// NormalizePath 规范化路径
func NormalizePath(path string) string {
	return filepath.ToSlash(filepath.Clean(path))
}

// JoinPath 连接路径
func JoinPath(parts ...string) string {
	return filepath.Join(parts...)
}

