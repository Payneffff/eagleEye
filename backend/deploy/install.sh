#!/bin/bash

# EagleEye 安装脚本
# 适用于 Ubuntu 24.04 LTS

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 配置
INSTALL_DIR="/opt/eagleeye"
USER="eagleeye"
GO_VERSION="1.24.2"
PYTHON_VERSION="3.13"

echo -e "${GREEN}=== EagleEye 安防监控系统安装脚本 ===${NC}"
echo ""

# 检查root权限
if [ "$EUID" -ne 0 ]; then 
    echo -e "${RED}请使用root权限运行此脚本${NC}"
    exit 1
fi

# 创建用户
echo -e "${YELLOW}创建 eagleeye 用户...${NC}"
if ! id "$USER" &>/dev/null; then
    useradd -r -s /bin/bash -d "$INSTALL_DIR" "$USER"
fi

# 安装依赖
echo -e "${YELLOW}安装系统依赖...${NC}"
apt-get update
apt-get install -y \
    postgresql-17 \
    postgresql-client-17 \
    redis-server \
    nginx \
    git \
    wget \
    curl \
    build-essential \
    libpq-dev

# 安装Go
echo -e "${YELLOW}安装 Go ${GO_VERSION}...${NC}"
if ! command -v go &> /dev/null || [ "$(go version | grep -oP '\d+\.\d+\.\d+')" != "$GO_VERSION" ]; then
    wget "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" -O /tmp/go.tar.gz
    rm -rf /usr/local/go
    tar -C /usr/local -xzf /tmp/go.tar.gz
    ln -sf /usr/local/go/bin/go /usr/local/bin/go
    ln -sf /usr/local/go/bin/gofmt /usr/local/bin/gofmt
fi

echo "Go版本: $(go version)"

# 安装Python 3.13
echo -e "${YELLOW}安装 Python ${PYTHON_VERSION}...${NC}"
apt-get install -y software-properties-common
add-apt-repository -y ppa:deadsnakes/ppa
apt-get update
apt-get install -y "python${PYTHON_VERSION}" "python${PYTHON_VERSION}-dev" "python${PYTHON_VERSION}-venv"

# 安装uv
echo -e "${YELLOW}安装 uv...${NC}"
curl -LsSf https://astral.sh/uv/install.sh | sh
mv /root/.local/bin/uv /usr/local/bin/uv

# 创建安装目录
echo -e "${YELLOW}创建安装目录...${NC}"
mkdir -p "$INSTALL_DIR"
mkdir -p "$INSTALL_DIR/logs"
mkdir -p "$INSTALL_DIR/config"
mkdir -p "$INSTALL_DIR/data"

# 设置权限
chown -R "$USER:$USER" "$INSTALL_DIR"

# 配置PostgreSQL
echo -e "${YELLOW}配置 PostgreSQL...${NC}"
su - postgres -c "psql -c \"CREATE USER eagleeye WITH PASSWORD 'eagleeye123';\" 2>/dev/null || true"
su - postgres -c "psql -c \"CREATE DATABASE eagleeye OWNER eagleeye;\" 2>/dev/null || true"
su - postgres -c "psql -c \"GRANT ALL PRIVILEGES ON DATABASE eagleeye TO eagleeye;\" 2>/dev/null || true"

# 配置Redis
echo -e "${YELLOW}配置 Redis...${NC}"
systemctl enable redis-server
systemctl start redis-server

# 配置Nginx
echo -e "${YELLOW}配置 Nginx...${NC}"
cp deploy/nginx.conf /etc/nginx/sites-available/eagleeye
ln -sf /etc/nginx/sites-available/eagleeye /etc/nginx/sites-enabled/
rm -f /etc/nginx/sites-enabled/default
nginx -t
systemctl restart nginx
systemctl enable nginx

echo ""
echo -e "${GREEN}=== 基础环境安装完成 ===${NC}"
echo ""
echo "下一步:"
echo "1. 将后端代码复制到 $INSTALL_DIR/backend"
echo "2. 将前端代码复制到 $INSTALL_DIR/frontend"
echo "3. 将AI引擎代码复制到 $INSTALL_DIR/ai-engine"
echo "4. 运行数据库初始化: cd $INSTALL_DIR/backend && go run scripts/init_db.go"
echo "5. 编译后端: cd $INSTALL_DIR/backend && go build -o server cmd/server/main.go"
echo "6. 安装AI引擎依赖: cd $INSTALL_DIR/ai-engine && uv pip install -e ."
echo "7. 启动服务: systemctl start eagleeye-server eagleeye-ai"
