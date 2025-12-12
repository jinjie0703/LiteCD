package deployer

import (
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"

	"LiteCD/config"
	"LiteCD/utils"

	"golang.org/x/crypto/ssh"
)

// Deployer 部署器
type Deployer struct {
	config *config.Config
	logger *utils.Logger
}

// NewDeployer 创建新的部署器
func NewDeployer(cfg *config.Config, logger *utils.Logger) *Deployer {
	return &Deployer{
		config: cfg,
		logger: logger,
	}
}

// Deploy 执行部署
func (d *Deployer) Deploy(targetName string, packagePath string) error {
	d.logger.Info("开始部署到: %s", targetName)

	// 获取部署目标
	target := d.config.GetDeploymentTarget(targetName)
	if target == nil {
		return fmt.Errorf("部署目标不存在: %s", targetName)
	}

	// 检查打包文件
	if !utils.FileExists(packagePath) {
		return fmt.Errorf("打包文件不存在: %s", packagePath)
	}

	d.logger.Debug("部署目标: %s@%s:%d", target.Server, target.Server, target.Port)
	d.logger.Debug("远程路径: %s", target.RemotePath)

	// 解析服务器地址
	user, host, err := utils.ParseServerAddress(target.Server)
	if err != nil {
		return err
	}

	// 建立 SSH 连接
	d.logger.Info("连接到服务器: %s@%s:%d", user, host, target.Port)

	client, err := d.createSSHClient(user, host, target.Port, target.PrivateKeyPath)
	if err != nil {
		return fmt.Errorf("SSH 连接失败: %w", err)
	}
	defer client.Close()

	d.logger.Success("SSH 连接成功")

	// 上传打包文件
	d.logger.Info("上传打包文件: %s", filepath.Base(packagePath))

	if err := d.uploadFile(client, packagePath, target.RemotePath); err != nil {
		return fmt.Errorf("上传文件失败: %w", err)
	}

	d.logger.Success("文件上传成功")

	// 解压文件
	remotePackageName := filepath.Base(packagePath)
	d.logger.Info("解压文件: %s", remotePackageName)

	if err := d.extractRemotePackage(client, target.RemotePath, remotePackageName); err != nil {
		return fmt.Errorf("解压文件失败: %w", err)
	}

	d.logger.Success("文件解压成功")

	// 如果需要重启 Nginx
	if target.RestartNginx {
		d.logger.Info("重启 Nginx")

		if err := d.restartNginx(client); err != nil {
			return fmt.Errorf("重启 Nginx 失败: %w", err)
		}

		d.logger.Success("Nginx 重启成功")
	}

	d.logger.Success("部署完成")
	return nil
}

// createSSHClient 创建 SSH 客户端
func (d *Deployer) createSSHClient(user, host string, port int, privateKeyPath string) (*ssh.Client, error) {
	var auth []ssh.AuthMethod

	// 如果指定了私钥路径，使用私钥认证
	if privateKeyPath != "" {
		key, err := os.ReadFile(privateKeyPath)
		if err != nil {
			return nil, fmt.Errorf("读取私钥失败: %w", err)
		}

		signer, err := ssh.ParsePrivateKey(key)
		if err != nil {
			return nil, fmt.Errorf("解析私钥失败: %w", err)
		}

		auth = append(auth, ssh.PublicKeys(signer))
	} else {
		// 尝试使用默认的私钥位置
		defaultKeyPaths := []string{
			filepath.Join(os.Getenv("HOME"), ".ssh", "id_rsa"),
			filepath.Join(os.Getenv("HOME"), ".ssh", "id_ed25519"),
		}

		for _, keyPath := range defaultKeyPaths {
			if utils.FileExists(keyPath) {
				key, err := os.ReadFile(keyPath)
				if err != nil {
					continue
				}

				signer, err := ssh.ParsePrivateKey(key)
				if err != nil {
					continue
				}

				auth = append(auth, ssh.PublicKeys(signer))
				break
			}
		}
	}

	if len(auth) == 0 {
		return nil, fmt.Errorf("没有可用的 SSH 认证方式")
	}

	// 创建 SSH 配置
	config := &ssh.ClientConfig{
		User: user,
		Auth: auth,
		HostKeyCallback: func(hostname string, remote net.Addr, key ssh.PublicKey) error {
			return nil
		},
	}

	// 连接到 SSH 服务器
	addr := fmt.Sprintf("%s:%d", host, port)
	client, err := ssh.Dial("tcp", addr, config)
	if err != nil {
		return nil, err
	}

	return client, nil
}

// uploadFile 上传文件到远程服务器
func (d *Deployer) uploadFile(client *ssh.Client, localPath, remotePath string) error {
	// 打开本地文件
	localFile, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("打开本地文件失败: %w", err)
	}
	defer localFile.Close()

	// 获取文件信息
	fileInfo, err := localFile.Stat()
	if err != nil {
		return fmt.Errorf("获取文件信息失败: %w", err)
	}

	// 创建 SFTP 会话
	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("创建 SSH 会话失败: %w", err)
	}
	defer session.Close()

	// 构建远程文件路径
	remoteFilePath := filepath.Join(remotePath, filepath.Base(localPath))
	remoteFilePath = strings.ReplaceAll(remoteFilePath, "\\", "/")

	// 使用 scp 上传文件
	go func() {
		w, _ := session.StdinPipe()
		defer w.Close()

		// 发送 scp 命令
		fmt.Fprintf(w, "C0644 %d %s\n", fileInfo.Size(), filepath.Base(localPath))

		// 发送文件内容
		io.Copy(w, localFile)

		// 发送结束标记
		fmt.Fprint(w, "\x00")
	}()

	// 执行 scp 命令
	cmd := fmt.Sprintf("scp -t %s", remotePath)
	if err := session.Run(cmd); err != nil {
		// 如果 scp 失败，尝试使用 sftp
		d.logger.Debug("scp 上传失败，尝试使用 sftp")
		return d.uploadFileWithSFTP(client, localPath, remotePath)
	}

	return nil
}

// uploadFileWithSFTP 使用 SFTP 上传文件
func (d *Deployer) uploadFileWithSFTP(client *ssh.Client, localPath, remotePath string) error {
	// 这是一个简化的实现，实际上需要使用 sftp 库
	// 为了简化，我们使用 scp 命令通过 SSH 执行

	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("创建 SSH 会话失败: %w", err)
	}
	defer session.Close()

	// 读取本地文件
	fileData, err := os.ReadFile(localPath)
	if err != nil {
		return fmt.Errorf("读取本地文件失败: %w", err)
	}

	// 使用 cat 命令写入远程文件
	remoteFilePath := filepath.Join(remotePath, filepath.Base(localPath))
	remoteFilePath = strings.ReplaceAll(remoteFilePath, "\\", "/")

	cmd := fmt.Sprintf("cat > %s", remoteFilePath)
	session.Stdin = strings.NewReader(string(fileData))

	if err := session.Run(cmd); err != nil {
		return fmt.Errorf("执行远程命令失败: %w", err)
	}

	return nil
}

// extractRemotePackage 在远程服务器上解压文件
func (d *Deployer) extractRemotePackage(client *ssh.Client, remotePath, packageName string) error {
	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("创建 SSH 会话失败: %w", err)
	}
	defer session.Close()

	remotePackagePath := filepath.Join(remotePath, packageName)
	remotePackagePath = strings.ReplaceAll(remotePackagePath, "\\", "/")

	// 构建解压命令
	var cmd string
	if strings.HasSuffix(packageName, ".tar.gz") {
		cmd = fmt.Sprintf("cd %s && tar -xzf %s && rm %s", remotePath, packageName, packageName)
	} else if strings.HasSuffix(packageName, ".zip") {
		cmd = fmt.Sprintf("cd %s && unzip -o %s && rm %s", remotePath, packageName, packageName)
	} else {
		return fmt.Errorf("不支持的打包格式: %s", packageName)
	}

	d.logger.Debug("执行远程命令: %s", cmd)

	if err := session.Run(cmd); err != nil {
		return fmt.Errorf("执行远程命令失败: %w", err)
	}

	return nil
}

// restartNginx 重启 Nginx
func (d *Deployer) restartNginx(client *ssh.Client) error {
	session, err := client.NewSession()
	if err != nil {
		return fmt.Errorf("创建 SSH 会话失败: %w", err)
	}
	defer session.Close()

	// 执行重启命令
	cmd := "sudo systemctl restart nginx"
	d.logger.Debug("执行远程命令: %s", cmd)

	if err := session.Run(cmd); err != nil {
		// 尝试其他重启方式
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

	return nil
}

// GetDeploymentTargets 获取所有部署目标
func (d *Deployer) GetDeploymentTargets() []string {
	var targets []string
	for _, dep := range d.config.Deployments {
		targets = append(targets, dep.Name)
	}
	return targets
}

