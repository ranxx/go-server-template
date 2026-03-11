
.PHONY: local migrate linux docker docs docker-local prod test vc

local:
	go run cmd/server/main.go --config config/config.local.yaml --skip-migrate true > logs/server.log 2>&1

migrate:
	go run cmd/server/main.go --config config/config.local.yaml

linux:
	rm -rf ./bin/jellyfish
	GO111MODULE=on GOPROXY=https://goproxy.cn,direct GOSUMDB=sum.golang.google.cn CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/jellyfish cmd/server/main.go

docker:
	cd cmd/server && ./build_all.sh dev

vc:
	cd cmd/server && ./build_all.sh vc

prod:
	cd cmd/server && ./build_all.sh prod

test:
	cd cmd/server && ./build_all.sh test

# Makefile 建议修改如下：
docs:
	# 生成错误码消息 mapping
	go generate ./...
	# 生成 WebSocket 文档
	go generate ./app/router/ws/...
	# 生成用户端文档 (排除 admin 目录)
	swag init --parseDependency -g ../../main.go -d app/router -o ./docs/user --instanceName user
	# 生成后台端文档 (仅扫描 admin 目录)
	swag init --parseDependency -g doc.go -d admin -o ./docs/admin --instanceName admin

# 跨平台 Docker 构建（支持 macOS、Linux、Windows）
docker-local:
	cd cmd/server && go run build.go
