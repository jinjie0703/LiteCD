package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// ProjectConfig 项目配置
type ProjectConfig struct {
	Name          string `yaml:"name"`
	Root          string `yaml:"root"`
	BuildCommand  string `yaml:"build_command"`
	BuildOutput   string `yaml:"build_output"`
	PackageFormat string `yaml:"package_format"` // tar.gz 或 zip
}

// DeploymentTarget 部署目标
type DeploymentTarget struct {
	Name          string `yaml:"name"`
	Server        string `yaml:"server"` // user@host
	Port          int    `yaml:"port"`
	RemotePath    string `yaml:"remote_path"`
	NginxConfig   string `yaml:"nginx_config"`
	RestartNginx  bool   `yaml:"restart_nginx"`
	PrivateKeyPath string `yaml:"private_key_path"`
}

// Config 主配置结构
type Config struct {
	Project     ProjectConfig      `yaml:"project"`
	Deployments []DeploymentTarget `yaml:"deployment"`
}

// LoadConfig 从文件加载配置
func LoadConfig(configPath string) (*Config, error) {
	// 如果没有指定路径，使用默认路径
	if configPath == "" {
		configPath = "litecd.yaml"
	}

	// 检查文件是否存在
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("配置文件不存在: %s", configPath)
	}

	// 读取文件
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	// 解析 YAML
	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	// 验证配置
	if err := config.Validate(); err != nil {
		return nil, err
	}

	// 设置默认值
	config.setDefaults()

	return &config, nil
}

// Validate 验证配置
func (c *Config) Validate() error {
	if c.Project.Name == "" {
		return fmt.Errorf("项目名称不能为空")
	}

	if c.Project.BuildCommand == "" {
		return fmt.Errorf("构建命令不能为空")
	}

	if c.Project.BuildOutput == "" {
		return fmt.Errorf("构建输出目录不能为空")
	}

	if len(c.Deployments) == 0 {
		return fmt.Errorf("至少需要一个部署目标")
	}

	for _, dep := range c.Deployments {
		if dep.Name == "" {
			return fmt.Errorf("部署目标名称不能为空")
		}
		if dep.Server == "" {
			return fmt.Errorf("部署目标服务器不能为空")
		}
		if dep.RemotePath == "" {
			return fmt.Errorf("部署目标远程路径不能为空")
		}
	}

	return nil
}

// setDefaults 设置默认值
func (c *Config) setDefaults() {
	if c.Project.Root == "" {
		c.Project.Root = "./"
	}

	if c.Project.PackageFormat == "" {
		c.Project.PackageFormat = "tar.gz"
	}

	for i := range c.Deployments {
		if c.Deployments[i].Port == 0 {
			c.Deployments[i].Port = 22
		}
	}
}

// GetDeploymentTarget 获取指定名称的部署目标
func (c *Config) GetDeploymentTarget(name string) *DeploymentTarget {
	for i := range c.Deployments {
		if c.Deployments[i].Name == name {
			return &c.Deployments[i]
		}
	}
	return nil
}

// GetAbsolutePath 获取绝对路径
func (c *Config) GetAbsolutePath(path string) (string, error) {
	if filepath.IsAbs(path) {
		return path, nil
	}
	return filepath.Abs(filepath.Join(c.Project.Root, path))
}

// SaveConfig 保存配置到文件
func (c *Config) SaveConfig(configPath string) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("写入配置文件失败: %w", err)
	}

	return nil
}

