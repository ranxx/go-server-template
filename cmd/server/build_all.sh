#!/bin/bash

# 默认值
ENV=${1:-"dev"}
IMAGE_NAME="aaxing/go-server-template"
REGISTER_URL="registry.cn-hangzhou.aliyuncs.com"

# 根据环境设置镜像后缀
case $ENV in
  "prod")
    IMAGE_NAME="${IMAGE_NAME}-prod"
    IMAGE_TAG="latest"
    ;;
  "test")
    IMAGE_NAME="${IMAGE_NAME}-test"
    IMAGE_TAG="latest"
    ;;
  "vc")
    IMAGE_NAME="${IMAGE_NAME}-vc"
    IMAGE_TAG="latest"
    ;;
  "dev")
    IMAGE_NAME="${IMAGE_NAME}-dev"
    IMAGE_TAG="latest"
    ;;
  *)
    echo "Unknown environment: $ENV. Usage: $0 [dev|prod|vc|test]"
    exit 1
    ;;
esac

FULL_IMAGE="${IMAGE_NAME}:${IMAGE_TAG}"
ALIYUN_IMAGE="${REGISTER_URL}/${FULL_IMAGE}"

echo "Building for environment: $ENV"
echo "Image name: $FULL_IMAGE"

# 编译
GO111MODULE=on GOPROXY=https://goproxy.cn,direct GOSUMDB=sum.golang.google.cn CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o starter

# 准备资源
rm -rf template .well-known
cp -r ../../template ./template
[ -d "../../.well-known" ] && cp -r ../../.well-known ./.well-known || mkdir -p .well-known

# 清理旧镜像（可选）
docker rmi $FULL_IMAGE 2>/dev/null
docker rmi $ALIYUN_IMAGE 2>/dev/null

# 构建镜像
docker buildx build --platform linux/amd64 --load -t $FULL_IMAGE .
docker tag $FULL_IMAGE $ALIYUN_IMAGE
docker push $ALIYUN_IMAGE

# 清理构建产物
rm -rf starter template .well-known
echo "Build and push finished for $ENV"
