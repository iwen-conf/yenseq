.PHONY: all dist backend-test ui-test ui-build ui-e2e capture-screenshots verify release-prep

all: verify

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

dist:
	@echo "构建 Linux amd64 产物到 dist/..."
	sh build.sh
