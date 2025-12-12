# LiteCD - 轻量级持续部署工具

一个轻量级的 CD（持续部署）工具，用于本地构建、打包和部署 Web 前端项目到服务器。

## 功能特性

- ✅ **本地构建**：支持自定义构建命令（npm build、yarn build 等）
- ✅ **自动打包**：将构建产物打包成 tar.gz 或 zip
- ✅ **远程部署**：通过 SSH/SCP 将包上传到服务器
- ✅ **Nginx 管理**：自动配置和重启 Nginx
- ✅ **配置管理**：支持 YAML 配置文件
- ✅ **日志记录**：详细的部署日志
- 🔄 **可扩展**：易于添加更多部署目标

## 快速开始

### 安装

```bash
go build -o litecd.exe
```

### 配置

创建 `litecd.yaml` 配置文件：

```yaml
project:
  name: my-web-app
  root: ./
  build_command: npm run build
  build_output: dist

deployment:
  - name: production
    server: user@example.com
    port: 22
    remote_path: /var/www/my-app
    nginx_config: /etc/nginx/sites-available/my-app
    restart_nginx: true
```

### 使用

```bash
# 构建和部署到生产环境
./litecd.exe deploy production

# 仅构建
./litecd.exe build

# 仅打包
./litecd.exe package

# 查看帮助
./litecd.exe help
```

## 项目结构

```
LiteCD/
├── main.go              # 程序入口
├── config/
│   └── config.go        # 配置管理
├── builder/
│   └── builder.go       # 构建模块
├── packager/
│   └── packager.go      # 打包模块
├── deployer/
│   └── deployer.go      # 部署模块
├── nginx/
│   └── nginx.go         # Nginx 管理
├── utils/
│   └── utils.go         # 工具函数
└── litecd.yaml          # 配置文件示例
```

## 依赖

- Go 1.16+
- SSH 客户端（用于远程部署）
- tar/zip（用于打包）

## 许可证

MIT

