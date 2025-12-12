#!/bin/bash

# LiteCD Unix/Linux/Mac 构建脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;36m'
NC='\033[0m' # No Color

# 日志函数
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

# 检查 Go 是否安装
check_go() {
    log_info "检查 Go 环境..."
    
    if ! command -v go &> /dev/null; then
        log_error "Go 未安装，请先安装 Go"
        return 1
    fi
    
    version=$(go version)
    log_success "Go 已安装: $version"
    return 0
}

# 下载依赖
download_dependencies() {
    log_info "下载依赖..."
    
    if ! go mod download; then
        log_error "下载依赖失败"
        return 1
    fi
    
    if ! go mod tidy; then
        log_error "整理依赖失败"
        return 1
    fi
    
    log_success "依赖下载完成"
    return 0
}

# 构建项目
build_project() {
    log_info "构建项目..."
    
    if ! go build -o litecd; then
        log_error "构建失败"
        return 1
    fi
    
    log_success "构建完成: litecd"
    return 0
}

# 运行项目
run_project() {
    log_info "运行项目..."
    
    if [ ! -f "./litecd" ]; then
        log_warning "litecd 不存在，先构建项目..."
        if ! build_project; then
            return 1
        fi
    fi
    
    ./litecd "$@"
}

# 清理
clean_project() {
    log_info "清理构建产物..."
    
    if [ -f "./litecd" ]; then
        rm -f ./litecd
        log_success "清理完成"
    else
        log_warning "没有找到构建产物"
    fi
    
    go clean
    return 0
}

# 初始化配置
init_config() {
    log_info "初始化配置..."
    
    if [ ! -f "./litecd" ]; then
        log_warning "litecd 不存在，先构建项目..."
        if ! build_project; then
            return 1
        fi
    fi
    
    ./litecd init
    log_success "配置初始化完成"
    return 0
}

# 验证配置
validate_config() {
    log_info "验证配置..."
    
    if [ ! -f "./litecd" ]; then
        log_warning "litecd 不存在，先构建项目..."
        if ! build_project; then
            return 1
        fi
    fi
    
    ./litecd validate
    log_success "配置验证完成"
    return 0
}

# 列出部署目标
list_targets() {
    log_info "列出部署目标..."
    
    if [ ! -f "./litecd" ]; then
        log_warning "litecd 不存在，先构建项目..."
        if ! build_project; then
            return 1
        fi
    fi
    
    ./litecd list
    return 0
}

# 显示帮助
show_help() {
    cat << EOF
LiteCD Unix/Linux/Mac 构建脚本

用法: ./build.sh [命令] [选项]

命令:
  build       - 构建项目（默认）
  run         - 运行项目
  clean       - 清理构建产物
  init        - 初始化配置
  validate    - 验证配置
  list        - 列出部署目标
  help        - 显示此帮助信息

示例:
  ./build.sh build
  ./build.sh run
  ./build.sh clean
  ./build.sh init
  ./build.sh validate
  ./build.sh list

EOF
}

# 主程序
main() {
    echo -e "${BLUE}╔════════════════════════════════════════╗${NC}"
    echo -e "${BLUE}║    LiteCD Unix/Linux/Mac 构建脚本    ║${NC}"
    echo -e "${BLUE}╚════════════════════════════════════════╝${NC}"
    echo ""
    
    # 检查 Go
    if ! check_go; then
        exit 1
    fi
    
    echo ""
    
    # 处理命令
    command="${1:-build}"
    shift || true
    
    case "$command" in
        build)
            if ! download_dependencies; then exit 1; fi
            if ! build_project; then exit 1; fi
            ;;
        run)
            if ! download_dependencies; then exit 1; fi
            if ! build_project; then exit 1; fi
            run_project "$@"
            ;;
        clean)
            clean_project
            ;;
        init)
            init_config
            ;;
        validate)
            validate_config
            ;;
        list)
            list_targets
            ;;
        help)
            show_help
            ;;
        *)
            log_error "未知的命令: $command"
            show_help
            exit 1
            ;;
    esac
    
    echo ""
    log_success "完成！"
}

# 运行主程序
main "$@"

