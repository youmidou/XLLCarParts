#!/bin/bash

#----------------------------------------------------------------
# 生成 protobuf Go 代码脚本
# 从 proto/ 目录读取 .proto 文件，生成 .pb.go 文件到当前目录
#----------------------------------------------------------------

set -e

# 获取脚本所在目录
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# proto 文件目录
PROTO_DIR="./proto"
# 输出目录（当前目录）
OUTPUT_DIR="."

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 检查 proto 目录是否存在
if [ ! -d "$PROTO_DIR" ]; then
    echo -e "${RED}错误: proto 目录不存在: $PROTO_DIR${NC}"
    exit 1
fi

# 检查 protoc 是否安装
if ! command -v protoc &> /dev/null; then
    echo -e "${RED}错误: protoc 未安装${NC}"
    echo "请安装 protoc: https://github.com/protocolbuffers/protobuf/releases"
    exit 1
fi

# 检查 protoc-gen-go 是否安装（使用旧版本以兼容原有代码）
if ! command -v protoc-gen-go &> /dev/null; then
    echo -e "${YELLOW}警告: protoc-gen-go 未安装${NC}"
    echo "正在尝试安装旧版本的 protoc-gen-go (v1.3.5) 以兼容原有代码..."
    go install github.com/golang/protobuf/protoc-gen-go@v1.3.5
    if [ $? -ne 0 ]; then
        echo -e "${RED}错误: 无法安装 protoc-gen-go${NC}"
        exit 1
    fi
fi

# 检查是否安装了新版本的 protoc-gen-go（如果安装了，给出提示）
if command -v protoc-gen-go &> /dev/null; then
    # 检查版本
    VERSION=$(protoc-gen-go --version 2>&1 || echo "unknown")
    if echo "$VERSION" | grep -q "protoc-gen-go v1\.[4-9]\|protoc-gen-go v[2-9]"; then
        echo -e "${YELLOW}警告: 检测到新版本的 protoc-gen-go${NC}"
        echo -e "${YELLOW}为了兼容原有代码，建议使用旧版本: github.com/golang/protobuf/protoc-gen-go@v1.3.5${NC}"
        echo -e "${YELLOW}新版本会生成单独的 _grpc.pb.go 文件，而旧版本会将 gRPC 代码生成在同一文件中${NC}"
    fi
fi

echo -e "${GREEN}开始生成 protobuf Go 代码...${NC}"
echo "Proto 目录: $PROTO_DIR"
echo "输出目录: $OUTPUT_DIR"
echo ""

# 获取所有 proto 文件
proto_files=$(find "$PROTO_DIR" -name "*.proto" | sort)

if [ -z "$proto_files" ]; then
    echo -e "${YELLOW}警告: 未找到任何 .proto 文件${NC}"
    exit 0
fi

# 统计信息
success_count=0
fail_count=0

# 循环处理每个 proto 文件
for proto_file in $proto_files; do
    # 获取文件名（不含路径和后缀）
    base_file=$(basename "$proto_file" .proto)
    
    echo -e "${GREEN}正在处理: $base_file.proto${NC}"
    
    # 生成 Go 代码
    # --proto_path 指定导入路径，--go_out 指定输出目录
    # 使用 paths=source_relative 保持文件在当前目录，包名由 go_package 选项指定
    protoc \
        --proto_path="$PROTO_DIR" \
        --go_out="$OUTPUT_DIR" \
        --go_opt=paths=source_relative \
        "$proto_file"
    
    if [ $? -eq 0 ]; then
        echo -e "  ${GREEN}✓${NC} 生成 $base_file.pb.go 成功"
        ((success_count++))
    else
        echo -e "  ${RED}✗${NC} 生成 $base_file.pb.go 失败"
        ((fail_count++))
    fi
    
    # 检查文件是否包含 service 定义（gRPC 服务）
    if grep -q "^service\|^rpc" "$proto_file"; then
        echo -e "  ${GREEN}检测到 gRPC 服务定义${NC}"
        
        # 使用旧版本的 protoc-gen-go，它会将 gRPC 代码生成在同一文件中
        # 如果使用新版本，需要单独生成 gRPC 代码
        if command -v protoc-gen-go-grpc &> /dev/null; then
            # 新版本：生成单独的 gRPC 文件
            protoc \
                --proto_path="$PROTO_DIR" \
                --go-grpc_out="$OUTPUT_DIR" \
                --go-grpc_opt=paths=source_relative \
                "$proto_file"
            
            if [ $? -eq 0 ]; then
                echo -e "  ${GREEN}✓${NC} 生成 gRPC 代码成功 (新版本，单独文件)"
            else
                echo -e "  ${RED}✗${NC} 生成 gRPC 代码失败"
                ((fail_count++))
            fi
        else
            # 旧版本：gRPC 代码已经包含在主文件中
            echo -e "  ${GREEN}✓${NC} gRPC 代码已包含在主文件中 (旧版本)"
        fi
    fi
    
    echo ""
done

# 输出统计信息
echo "----------------------------------------"
echo -e "${GREEN}生成完成!${NC}"
echo "成功: $success_count 个文件"
if [ $fail_count -gt 0 ]; then
    echo -e "${RED}失败: $fail_count 个文件${NC}"
fi
echo "----------------------------------------"
