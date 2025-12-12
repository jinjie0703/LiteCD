package builder

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"LiteCD/config"
	"LiteCD/utils"
)

// Builder 构建器
type Builder struct {
	config *config.Config
	logger *utils.Logger
}

// NewBuilder 创建新的构建器
func NewBuilder(cfg *config.Config, logger *utils.Logger) *Builder {
	return &Builder{
		config: cfg,
		logger: logger,
	}
}

// Build 执行构建
func (b *Builder) Build() error {
	b.logger.Info("开始构建项目: %s", b.config.Project.Name)

	// 获取项目根目录的绝对路径
	projectRoot, err := filepath.Abs(b.config.Project.Root)
	if err != nil {
		return fmt.Errorf("获取项目根目录失败: %w", err)
	}

	// 检查项目根目录是否存在
	if !utils.DirExists(projectRoot) {
		return fmt.Errorf("项目根目录不存在: %s", projectRoot)
	}

	b.logger.Debug("项目根目录: %s", projectRoot)

	// 清理旧的构建输出
	buildOutput := filepath.Join(projectRoot, b.config.Project.BuildOutput)
	if utils.DirExists(buildOutput) {
		b.logger.Info("清理旧的构建输出: %s", buildOutput)
		if err := utils.RemoveDir(buildOutput); err != nil {
			b.logger.Error("清理构建输出失败: %v", err)
			// 不中断，继续执行
		}
	}

	// 执行构建命令
	b.logger.Info("执行构建命令: %s", b.config.Project.BuildCommand)

	// 解析构建命令
	parts := strings.Fields(b.config.Project.BuildCommand)
	if len(parts) == 0 {
		return fmt.Errorf("构建命令为空")
	}

	command := parts[0]
	args := parts[1:]

	// 执行命令
	if err := utils.ExecuteCommand(command, args, projectRoot, b.logger); err != nil {
		return fmt.Errorf("构建失败: %w", err)
	}

	// 验证构建输出
	if !utils.DirExists(buildOutput) {
		return fmt.Errorf("构建输出目录不存在: %s", buildOutput)
	}

	// 检查输出目录是否为空
	entries, err := os.ReadDir(buildOutput)
	if err != nil {
		return fmt.Errorf("读取构建输出目录失败: %w", err)
	}

	if len(entries) == 0 {
		return fmt.Errorf("构建输出目录为空: %s", buildOutput)
	}

	b.logger.Success("构建完成，输出目录: %s", buildOutput)
	return nil
}

// GetBuildOutputPath 获取构建输出路径
func (b *Builder) GetBuildOutputPath() (string, error) {
	projectRoot, err := filepath.Abs(b.config.Project.Root)
	if err != nil {
		return "", err
	}

	return filepath.Join(projectRoot, b.config.Project.BuildOutput), nil
}

// Clean 清理构建输出
func (b *Builder) Clean() error {
	b.logger.Info("清理构建输出")

	buildOutput, err := b.GetBuildOutputPath()
	if err != nil {
		return err
	}

	if utils.DirExists(buildOutput) {
		if err := utils.RemoveDir(buildOutput); err != nil {
			return fmt.Errorf("清理失败: %w", err)
		}
		b.logger.Success("清理完成")
	} else {
		b.logger.Info("构建输出目录不存在，无需清理")
	}

	return nil
}

// ValidateBuildEnvironment 验证构建环境
func (b *Builder) ValidateBuildEnvironment() error {
	b.logger.Info("验证构建环境")

	// 检查项目根目录
	projectRoot, err := filepath.Abs(b.config.Project.Root)
	if err != nil {
		return fmt.Errorf("获取项目根目录失败: %w", err)
	}

	if !utils.DirExists(projectRoot) {
		return fmt.Errorf("项目根目录不存在: %s", projectRoot)
	}

	// 检查构建命令中的工具是否可用
	parts := strings.Fields(b.config.Project.BuildCommand)
	if len(parts) > 0 {
		command := parts[0]
		_, err := utils.ExecuteCommandWithOutput("which", []string{command}, projectRoot, b.logger)
		if err != nil {
			b.logger.Error("构建工具不可用: %s", command)
			// 在 Windows 上可能不支持 which 命令，不中断
		}
	}

	b.logger.Success("构建环境验证完成")
	return nil
}

