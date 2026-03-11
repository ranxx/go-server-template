FROM ubuntu:24.04

# 设置时区
ENV TZ=Asia/Shanghai
RUN ln -snf /usr/share/zoneinfo/$TZ /etc/localtime && echo $TZ > /etc/timezone

# 使用阿里云镜像加速
RUN sed -i 's/archive.ubuntu.com/mirrors.aliyun.com/g' /etc/apt/sources.list.d/ubuntu.sources \
    && sed -i 's/security.ubuntu.com/mirrors.aliyun.com/g' /etc/apt/sources.list.d/ubuntu.sources

# 安装 librsvg 用于 SVG 渲染，fontconfig 用于字体管理，和 ca-certificates 用于 HTTPS 证书验证
# Ubuntu 官方仓库提供 librsvg2-bin 包（包含 rsvg-convert 命令）
RUN apt-get update \
    && apt-get install -y --no-install-recommends librsvg2-bin fontconfig ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY starter starter
COPY template template

# 安装自定义字体到系统
RUN mkdir -p /usr/share/fonts/truetype/custom \
    && cp template/fonts/*.ttf /usr/share/fonts/truetype/custom/ 2>/dev/null || true \
    && fc-cache -f -v

RUN chmod +x /app/starter

EXPOSE 12350

ENTRYPOINT ["/app/starter"]

CMD ["--config=/app/config/config.yaml"]