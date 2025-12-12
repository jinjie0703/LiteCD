package nginx

import (
	"fmt"
	"os"
	"strings"

	"LiteCD/config"
	"LiteCD/utils"
	"golang.org/x/crypto/ssh"
)

// NginxManager Nginx 管理器
type NginxManager struct {
	config *config.Config
	logger *utils.Logger
}

// NewNginxManager 创建新的 Nginx 管理器
func NewNginxManager(cfg *config.Config, logger *utils.Logger) *NginxManager {
	return &NginxManager{
		config: cfg,
		logger: logger,
	}
}

// GenerateConfig 生成 Nginx 配置
func (nm *NginxManager) GenerateConfig(target *config.DeploymentTarget, projectName string) string {
	config := fmt.Sprintf(`# LiteCD 自动生成的 Nginx 配置
# 项目: %s
# 部署目标: %s

server {
    listen 80;
    server_name _;

    # 日志配置
    access_log /var/log/nginx/%s_access.log;
    error_log /var/log/nginx/%s_error.log;

    # 根目录配置
    root %s;
    index index.html index.htm;

    # 静态文件缓存
    location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg|woff|woff2|ttf|eot)$ {
        expires 30d;
        add_header Cache-Control "public, immutable";
    }

    # SPA 路由配置
    location / {
        try_files $uri $uri/ /index.html;
    }

    # 禁止访问隐藏文件
    location ~ /\. {
        deny all;
    }

    # 禁止访问某些文件
    location ~ ~$ {
        deny all;
    }
}
`, projectName, target.Name, projectName, projectName, target.RemotePath)

	return config
}

// UploadConfig 上传 Nginx 配置到远程服务器
func (nm *NginxManager) UploadConfig(client *ssh.Client, target *config.DeploymentTarget, projectName string) error {
	nm.logger.Info("上传 Nginx 配置")

	// 生成配置内容
	configContent := nm.GenerateConfig(target, projectName)

	// 创建临时文件
	tempFile, err := os.CreateTemp("", "nginx_*.conf")
	if err != nil {
		return fmt.Errorf("创建临时文件失败: %w", err)
	}
	defer os.Remove(tempFile.Name())

	// 写入配置内容
	if _, err := tempFile.WriteString(configContent); err != nil {
		tempFile.Close()
		return fmt.Errorf("写入配置文件失败: %w", err)
	}
	tempFile.Close()

	// 上传配置文件
	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("创建 SSH 会话失败: %w", err)
	}
	defer session.Close()

	// 读取临时文件
	fileData, err := os.ReadFile(tempFile.Name())
	if err != nil {
		return fmt.Errorf("读取配置文件失败: %w", err)
	}

	// 使用 cat 命令写入远程文件
	cmd := fmt.Sprintf("sudo tee %s > /dev/null", target.NginxConfig)
	session.Stdin = strings.NewReader(string(fileData))

	if err := session.Run(cmd); err != nil {
		return fmt.Errorf("上传配置文件失败: %w", err)
	}

	nm.logger.Success("Nginx 配置上传成功")
	return nil
}

// TestConfig 测试 Nginx 配置
func (nm *NginxManager) TestConfig(client *ssh.Client) error {
	nm.logger.Info("测试 Nginx 配置")

	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("创建 SSH 会话失败: %w", err)
	}
	defer session.Close()

	// 执行配置测试命令
	cmd := "sudo nginx -t"
	if err := session.Run(cmd); err != nil {
		return fmt.Errorf("Nginx 配置测试失败: %w", err)
	}

	nm.logger.Success("Nginx 配置测试通过")
	return nil
}

// Reload 重新加载 Nginx 配置
func (nm *NginxManager) Reload(client *ssh.Client) error {
	nm.logger.Info("重新加载 Nginx 配置")

	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("创建 SSH 会话失败: %w", err)
	}
	defer session.Close()

	// 执行重新加载命令
	cmd := "sudo systemctl reload nginx"
	if err := session.Run(cmd); err != nil {
		// 尝试其他方式
		session.Close()
		session, err = client.NewSession()
		if err != nil {
			return fmt.Errorf("创建 SSH 会话失败: %w", err)
		}
		defer session.Close()

		cmd = "sudo service nginx reload"
		if err := session.Run(cmd); err != nil {
			return fmt.Errorf("重新加载 Nginx 失败: %w", err)
		}
	}

	nm.logger.Success("Nginx 配置重新加载成功")
	return nil
}

// Restart 重启 Nginx
func (nm *NginxManager) Restart(client *ssh.Client) error {
	nm.logger.Info("重启 Nginx")

	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("创建 SSH 会话失败: %w", err)
	}
	defer session.Close()

	// 执行重启命令
	cmd := "sudo systemctl restart nginx"
	if err := session.Run(cmd); err != nil {
		// 尝试其他方式
		session.Close()
		session, err = client.NewSession()
		if err != nil {
			return fmt.Errorf("创建 SSH 会话失败: %w", err)
		}
		defer session.Close()

		cmd = "sudo service nginx restart"
		if err := session.Run(cmd); err != nil {
			return fmt.Errorf("重启 Nginx 失败: %w", err)
		}
	}

	nm.logger.Success("Nginx 重启成功")
	return nil
}

// GetStatus 获取 Nginx 状态
func (nm *NginxManager) GetStatus(client *ssh.Client) (string, error) {
	nm.logger.Info("获取 Nginx 状态")

	session, err := client.NewSession()
	if err != nil {
		return "", fmt.Errorf("创建 SSH 会话失败: %w", err)
	}
	defer session.Close()

	// 执行状态查询命令
	cmd := "sudo systemctl status nginx"
	output, err := session.CombinedOutput(cmd)
	if err != nil {
		// 尝试其他方式
		session.Close()
		session, err = client.NewSession()
		if err != nil {
			return "", fmt.Errorf("创建 SSH 会话失败: %w", err)
		}
		defer session.Close()

		cmd = "sudo service nginx status"
		output, err = session.CombinedOutput(cmd)
		if err != nil {
			return "", fmt.Errorf("获取 Nginx 状态失败: %w", err)
		}
	}

	return string(output), nil
}

// ValidateConfig 验证 Nginx 配置
func (nm *NginxManager) ValidateConfig(configContent string) error {
	nm.logger.Info("验证 Nginx 配置")

	// 基本的配置验证
	if !strings.Contains(configContent, "server {") {
		return fmt.Errorf("无效的 Nginx 配置: 缺少 server 块")
	}

	if !strings.Contains(configContent, "listen") {
		return fmt.Errorf("无效的 Nginx 配置: 缺少 listen 指令")
	}

	nm.logger.Success("Nginx 配置验证通过")
	return nil
}

// GenerateAdvancedConfig 生成高级 Nginx 配置（支持 HTTPS、缓存等）
func (nm *NginxManager) GenerateAdvancedConfig(target *config.DeploymentTarget, projectName string, options map[string]interface{}) string {
	config := nm.GenerateConfig(target, projectName)

	// 如果提供了 HTTPS 配置
	if httpsEnabled, ok := options["https_enabled"].(bool); ok && httpsEnabled {
		if certPath, ok := options["cert_path"].(string); ok {
			if keyPath, ok := options["key_path"].(string); ok {
				httpsConfig := fmt.Sprintf(`
# HTTPS 配置
server {
    listen 443 ssl http2;
    server_name _;

    ssl_certificate %s;
    ssl_certificate_key %s;

    # SSL 安全配置
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;
    ssl_prefer_server_ciphers on;

    # 其他配置同上
    root %s;
    index index.html index.htm;

    location / {
        try_files $uri $uri/ /index.html;
    }
}

# HTTP 重定向到 HTTPS
server {
    listen 80;
    server_name _;
    return 301 https://$host$request_uri;
}
`, certPath, keyPath, target.RemotePath)

				config = httpsConfig
			}
		}
	}

	return config
}

