package main

import (
	"fmt"
	"os"

	"LiteCD/builder"
	"LiteCD/config"
	"LiteCD/deployer"
	"LiteCD/packager"
	"LiteCD/utils"

	"github.com/spf13/cobra"
)

var (
	configFile string
	verbose    bool
	logger     *utils.Logger
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "litecd",
		Short: "LiteCD - 轻量级持续部署工具",
		Long:  `一个轻量级的 CD 工具，用于本地构建、打包和部署 Web 前端项目到服务器。`,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			logger = utils.NewLogger(verbose)
		},
	}

	// 全局标志
	rootCmd.PersistentFlags().StringVarP(&configFile, "config", "c", "litecd.yaml", "配置文件路径")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "详细输出")

	// 添加子命令
	rootCmd.AddCommand(buildCmd)
	rootCmd.AddCommand(packageCmd)
	rootCmd.AddCommand(deployCmd)
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(validateCmd)
	rootCmd.AddCommand(listCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

// buildCmd 构建命令
var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "构建项目",
	Long:  `执行项目构建命令，生成构建产物。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// 加载配置
		cfg, err := config.LoadConfig(configFile)
		if err != nil {
			logger.Error("加载配置失败: %v", err)
			return err
		}

		// 创建构建器
		b := builder.NewBuilder(cfg, logger)

		// 验证构建环境
		if err := b.ValidateBuildEnvironment(); err != nil {
			logger.Error("构建环境验证失败: %v", err)
			return err
		}

		// 执行构建
		if err := b.Build(); err != nil {
			logger.Error("构建失败: %v", err)
			return err
		}

		return nil
	},
}

// packageCmd 打包命令
var packageCmd = &cobra.Command{
	Use:   "package",
	Short: "打包项目",
	Long:  `将构建产物打包成 tar.gz 或 zip 文件。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// 加载配置
		cfg, err := config.LoadConfig(configFile)
		if err != nil {
			logger.Error("加载配置失败: %v", err)
			return err
		}

		// 创建构建器
		b := builder.NewBuilder(cfg, logger)

		// 获取构建输出路径
		buildOutputPath, err := b.GetBuildOutputPath()
		if err != nil {
			logger.Error("获取构建输出路径失败: %v", err)
			return err
		}

		// 创建打包器
		p := packager.NewPackager(cfg, logger)

		// 执行打包
		packagePath, err := p.Package(buildOutputPath)
		if err != nil {
			logger.Error("打包失败: %v", err)
			return err
		}

		logger.Info("打包文件: %s", packagePath)
		return nil
	},
}

// deployCmd 部署命令
var deployCmd = &cobra.Command{
	Use:   "deploy [target]",
	Short: "部署项目到指定目标",
	Long:  `构建、打包并部署项目到指定的部署目标。`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		targetName := args[0]

		// 加载配置
		cfg, err := config.LoadConfig(configFile)
		if err != nil {
			logger.Error("加载配置失败: %v", err)
			return err
		}

		// 检查部署目标是否存在
		target := cfg.GetDeploymentTarget(targetName)
		if target == nil {
			logger.Error("部署目标不存在: %s", targetName)
			return fmt.Errorf("部署目标不存在: %s", targetName)
		}

		// 创建构建器
		b := builder.NewBuilder(cfg, logger)

		// 执行构建
		logger.Info("=== 开始构建 ===")
		if err := b.Build(); err != nil {
			logger.Error("构建失败: %v", err)
			return err
		}

		// 获取构建输出路径
		buildOutputPath, err := b.GetBuildOutputPath()
		if err != nil {
			logger.Error("获取构建输出路径失败: %v", err)
			return err
		}

		// 创建打包器
		logger.Info("=== 开始打包 ===")
		p := packager.NewPackager(cfg, logger)

		// 执行打包
		packagePath, err := p.Package(buildOutputPath)
		if err != nil {
			logger.Error("打包失败: %v", err)
			return err
		}

		// 创建部署器
		logger.Info("=== 开始部署 ===")
		d := deployer.NewDeployer(cfg, logger)

		// 执行部署
		if err := d.Deploy(targetName, packagePath); err != nil {
			logger.Error("部署失败: %v", err)
			return err
		}

		logger.Success("=== 部署完成 ===")
		return nil
	},
}

// initCmd 初始化命令
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "初始化配置文件",
	Long:  `创建一个示例配置文件。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// 检查配置文件是否已存在
		if utils.FileExists(configFile) {
			logger.Error("配置文件已存在: %s", configFile)
			return fmt.Errorf("配置文件已存在: %s", configFile)
		}

		// 创建示例配置
		cfg := &config.Config{
			Project: config.ProjectConfig{
				Name:          "my-web-app",
				Root:          "./",
				BuildCommand:  "npm run build",
				BuildOutput:   "dist",
				PackageFormat: "tar.gz",
			},
			Deployments: []config.DeploymentTarget{
				{
					Name:         "production",
					Server:       "user@example.com",
					Port:         22,
					RemotePath:   "/var/www/my-app",
					NginxConfig:  "/etc/nginx/sites-available/my-app",
					RestartNginx: true,
				},
			},
		}

		// 保存配置
		if err := cfg.SaveConfig(configFile); err != nil {
			logger.Error("保存配置失败: %v", err)
			return err
		}

		logger.Success("配置文件创建成功: %s", configFile)
		logger.Info("请编辑配置文件并填入实际的项目信息")

		return nil
	},
}

// validateCmd 验证命令
var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "验证配置文件",
	Long:  `验证配置文件的有效性。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// 加载配置
		cfg, err := config.LoadConfig(configFile)
		if err != nil {
			logger.Error("加载配置失败: %v", err)
			return err
		}

		logger.Success("配置文件验证通过")
		logger.Info("项目名称: %s", cfg.Project.Name)
		logger.Info("构建命令: %s", cfg.Project.BuildCommand)
		logger.Info("构建输出: %s", cfg.Project.BuildOutput)
		logger.Info("打包格式: %s", cfg.Project.PackageFormat)
		logger.Info("部署目标数量: %d", len(cfg.Deployments))

		for _, target := range cfg.Deployments {
			logger.Info("  - %s: %s@%s:%d", target.Name, target.Server, target.Server, target.Port)
		}

		return nil
	},
}

// listCmd 列表命令
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "列出所有部署目标",
	Long:  `列出配置文件中的所有部署目标。`,
	RunE: func(cmd *cobra.Command, args []string) error {
		// 加载配置
		cfg, err := config.LoadConfig(configFile)
		if err != nil {
			logger.Error("加载配置失败: %v", err)
			return err
		}

		logger.Info("部署目标列表:")
		for i, target := range cfg.Deployments {
			logger.Info("%d. %s", i+1, target.Name)
			logger.Info("   服务器: %s:%d", target.Server, target.Port)
			logger.Info("   远程路径: %s", target.RemotePath)
			logger.Info("   Nginx 配置: %s", target.NginxConfig)
			logger.Info("   重启 Nginx: %v", target.RestartNginx)
		}

		return nil
	},
}

