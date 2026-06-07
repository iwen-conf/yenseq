# 定义文件名变量，方便修改
LPK_FILE = cloudpsi.lpk

.PHONY: all build install backend-test ui-test ui-build ui-e2e capture-screenshots verify release-prep

# 默认执行 install
all: install

backend-test:
	@echo "运行后端测试..."
	cd backend && go test ./...

ui-test:
	@echo "运行前端单元测试..."
	cd ui && npm test

ui-build:
	@echo "构建前端..."
	cd ui && npm run build

ui-e2e:
	@echo "运行前端 E2E..."
	cd ui && ./node_modules/.bin/playwright install chromium && npm run test:e2e

capture-screenshots:
	@echo "生成提审截图..."
	cd ui && ./node_modules/.bin/playwright install chromium && npm run capture:screenshots

verify: backend-test ui-test ui-build ui-e2e
	@echo "验证全部通过"

release-prep: verify capture-screenshots
	@echo "提审素材已生成"

# 1. 构建任务
build:
	@echo "构建中..."
	lzc-cli project release -o $(LPK_FILE)

# 2. 安装任务 (依赖于 build，所以 build 会先执行)
install: build
	@echo "安装中..."
	lzc-cli app install $(LPK_FILE)
	@echo "构建完成已经安装"
