.PHONY: help build run test clean fmt lint install-deps

# 默认目标
help:
	@echo "LiteCD - 轻量级持续部署工具"
	@echo ""
	@echo "可用命令:"
	@echo "  make build          - 构建项目"
	@echo "  make run            - 运行项目"
	@echo "  make test           - 运行测试"
	@echo "  make clean          - 清理构建产物"
	@echo "  make fmt            - 格式化代码"
	@echo "  make lint           - 代码检查"
	@echo "  make install-deps   - 安装依赖"
	@echo "  make help           - 显示此帮助信息"

# 安装依赖
install-deps:
	@echo "下载 Go 依赖..."
	go mod download
	go mod tidy

# 构建项目
build: install-deps
	@echo "构建 LiteCD..."
	@if [ "$$(uname)" = "Darwin" ]; then \
		go build -o litecd; \
	elif [ "$$(uname)" = "Linux" ]; then \
		go build -o litecd; \
	else \
		go build -o litecd.exe; \
	fi
	@echo "构建完成！"

# 运行项目
run: build
	@echo "运行 LiteCD..."
	@if [ "$$(uname)" = "Darwin" ] || [ "$$(uname)" = "Linux" ]; then \
		./litecd; \
	else \
		./litecd.exe; \
	fi

# 运行测试
test:
	@echo "运行测试..."
	go test -v ./...

# 清理构建产物
clean:
	@echo "清理构建产物..."
	@if [ "$$(uname)" = "Darwin" ] || [ "$$(uname)" = "Linux" ]; then \
		rm -f litecd; \
	else \
		rm -f litecd.exe; \
	fi
	go clean

# 格式化代码
fmt:
	@echo "格式化代码..."
	go fmt ./...

# 代码检查
lint:
	@echo "运行代码检查..."
	go vet ./...

# 构建所有平台
build-all: install-deps
	@echo "构建所有平台..."
	GOOS=linux GOARCH=amd64 go build -o litecd-linux-amd64
	GOOS=darwin GOARCH=amd64 go build -o litecd-darwin-amd64
	GOOS=windows GOARCH=amd64 go build -o litecd-windows-amd64.exe
	@echo "构建完成！"

# 初始化配置
init:
	@echo "初始化配置..."
	@if [ "$$(uname)" = "Darwin" ] || [ "$$(uname)" = "Linux" ]; then \
		./litecd init; \
	else \
		./litecd.exe init; \
	fi

# 验证配置
validate: build
	@echo "验证配置..."
	@if [ "$$(uname)" = "Darwin" ] || [ "$$(uname)" = "Linux" ]; then \
		./litecd validate; \
	else \
		./litecd.exe validate; \
	fi

# 列出部署目标
list: build
	@echo "列出部署目标..."
	@if [ "$$(uname)" = "Darwin" ] || [ "$$(uname)" = "Linux" ]; then \
		./litecd list; \
	else \
		./litecd.exe list; \
	fi

