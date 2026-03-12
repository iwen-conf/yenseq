# 定义文件名变量，方便修改
LPK_FILE = cloudpsi.lpk

.PHONY: all build install

# 默认执行 install
all: install

# 1. 构建任务
build:
	@echo "构建中..."
	lzc-cli project build -o $(LPK_FILE)

# 2. 安装任务 (依赖于 build，所以 build 会先执行)
install: build
	@echo "安装中..."
	lzc-cli app install $(LPK_FILE)
	@echo "构建完成已经安装"

