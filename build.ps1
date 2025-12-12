# LiteCD Windows 构建脚本

param(
    [string]$Target = "build",
    [switch]$Verbose = $false
)

# 颜色定义
$Green = "Green"
$Red = "Red"
$Yellow = "Yellow"
$Blue = "Cyan"

function Write-Info {
    param([string]$Message)
    Write-Host "[INFO] $Message" -ForegroundColor $Blue
}

function Write-Success {
    param([string]$Message)
    Write-Host "[SUCCESS] $Message" -ForegroundColor $Green
}

function Write-Error {
    param([string]$Message)
    Write-Host "[ERROR] $Message" -ForegroundColor $Red
}

function Write-Warning {
    param([string]$Message)
    Write-Host "[WARNING] $Message" -ForegroundColor $Yellow
}

# 检查 Go 是否安装
function Check-Go {
    Write-Info "检查 Go 环境..."
    
    try {
        $version = go version
        Write-Success "Go 已安装: $version"
        return $true
    }
    catch {
        Write-Error "Go 未安装，请先安装 Go"
        return $false
    }
}

# 下载依赖
function Download-Dependencies {
    Write-Info "下载依赖..."
    
    try {
        go mod download
        go mod tidy
        Write-Success "依赖下载完成"
        return $true
    }
    catch {
        Write-Error "下载依赖失败: $_"
        return $false
    }
}

# 构建项目
function Build-Project {
    Write-Info "构建项目..."
    
    try {
        go build -o litecd.exe
        Write-Success "构建完成: litecd.exe"
        return $true
    }
    catch {
        Write-Error "构建失败: $_"
        return $false
    }
}

# 运行项目
function Run-Project {
    Write-Info "运行项目..."
    
    try {
        & .\litecd.exe
    }
    catch {
        Write-Error "运行失败: $_"
        return $false
    }
}

# 清理
function Clean-Project {
    Write-Info "清理构建产物..."
    
    try {
        if (Test-Path "litecd.exe") {
            Remove-Item "litecd.exe" -Force
            Write-Success "清理完成"
        }
        else {
            Write-Warning "没有找到构建产物"
        }
        
        go clean
        return $true
    }
    catch {
        Write-Error "清理失败: $_"
        return $false
    }
}

# 初始化配置
function Init-Config {
    Write-Info "初始化配置..."
    
    try {
        if (-not (Test-Path "litecd.exe")) {
            Write-Warning "litecd.exe 不存在，先构建项目..."
            if (-not (Build-Project)) {
                return $false
            }
        }
        
        & .\litecd.exe init
        Write-Success "配置初始化完成"
        return $true
    }
    catch {
        Write-Error "初始化失败: $_"
        return $false
    }
}

# 验证配置
function Validate-Config {
    Write-Info "验证配置..."
    
    try {
        if (-not (Test-Path "litecd.exe")) {
            Write-Warning "litecd.exe 不存在，先构建项目..."
            if (-not (Build-Project)) {
                return $false
            }
        }
        
        & .\litecd.exe validate
        Write-Success "配置验证完成"
        return $true
    }
    catch {
        Write-Error "验证失败: $_"
        return $false
    }
}

# 列出部署目标
function List-Targets {
    Write-Info "列出部署目标..."
    
    try {
        if (-not (Test-Path "litecd.exe")) {
            Write-Warning "litecd.exe 不存在，先构建项目..."
            if (-not (Build-Project)) {
                return $false
            }
        }
        
        & .\litecd.exe list
        return $true
    }
    catch {
        Write-Error "列表获取失败: $_"
        return $false
    }
}

# 显示帮助
function Show-Help {
    Write-Host @"
LiteCD Windows 构建脚本

用法: .\build.ps1 [选项]

选项:
  build       - 构建项目（默认）
  run         - 运行项目
  clean       - 清理构建产物
  init        - 初始化配置
  validate    - 验证配置
  list        - 列出部署目标
  help        - 显示此帮助信息

示例:
  .\build.ps1 build
  .\build.ps1 run
  .\build.ps1 clean
  .\build.ps1 init
  .\build.ps1 validate
  .\build.ps1 list

"@
}

# 主程序
function Main {
    Write-Host "╔════════════════════════════════════════╗" -ForegroundColor $Blue
    Write-Host "║        LiteCD Windows 构建脚本        ║" -ForegroundColor $Blue
    Write-Host "╚════════════════════════════════════════╝" -ForegroundColor $Blue
    Write-Host ""
    
    # 检查 Go
    if (-not (Check-Go)) {
        exit 1
    }
    
    Write-Host ""
    
    # 处理目标
    switch ($Target.ToLower()) {
        "build" {
            if (-not (Download-Dependencies)) { exit 1 }
            if (-not (Build-Project)) { exit 1 }
        }
        "run" {
            if (-not (Download-Dependencies)) { exit 1 }
            if (-not (Build-Project)) { exit 1 }
            Run-Project
        }
        "clean" {
            Clean-Project
        }
        "init" {
            Init-Config
        }
        "validate" {
            Validate-Config
        }
        "list" {
            List-Targets
        }
        "help" {
            Show-Help
        }
        default {
            Write-Error "未知的目标: $Target"
            Show-Help
            exit 1
        }
    }
    
    Write-Host ""
    Write-Success "完成！"
}

# 运行主程序
Main

