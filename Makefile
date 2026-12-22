PNPM ?= pnpm
GO ?= go

.PHONY: help install web run test build vet check packages linux windows android dev-android

help: ## 显示可用目标
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "%-14s %s\n", $$1, $$2}'

install: ## 安装前端依赖
	$(PNPM) -C web install

web: ## 构建 SvelteKit 前端
	$(PNPM) -C web build

run: web ## 本地运行
	$(GO) run .

test: ## 跑全部测试
	$(GO) test ./...

build: ## 编译 Go 代码
	$(GO) build ./...

vet: ## 静态检查
	$(GO) vet ./...

check: ## 全量检查（提交前跑）
	$(GO) test ./...
	$(GO) build ./...
	$(GO) vet ./...
	$(PNPM) -C web check
	$(PNPM) -C web build

packages: linux windows ## 构建 Linux deb 与 Windows 安装程序

linux: web ## 构建 Linux deb 安装包
	$(GO) tool mygo build -platform linux/amd64

windows: web ## 构建 Windows 安装程序
	$(GO) tool mygo build -platform windows/amd64

android: web ## 构建 Android 签名包（通用 APK/AAB + 按 ABI 拆分的 APK，交互输入密码）
	@password="$$MYGO_ANDROID_KEYSTORE_PASSWORD"; \
	if [ -z "$$password" ]; then \
		printf "Android keystore 密码: "; \
		if [ -t 0 ]; then stty -echo; fi; \
		read -r password; \
		if [ -t 0 ]; then stty echo; fi; \
		echo; \
	fi; \
	export MYGO_ANDROID_KEYSTORE_PASSWORD="$$password"; \
	export GOFLAGS="-tags=no_default_driver"; \
	export MYGO_LDFLAGS="-checklinkname=0"; \
	set -e; \
	mkdir -p dist/android; \
	rm -f dist/android/*.apk dist/android/*.aab; \
	tmp="$$(mktemp -d)"; \
	trap 'rm -rf "$$tmp"' EXIT INT TERM; \
	$(GO) tool mygo build -platform android -o "$$tmp/universal"; \
	cp "$$tmp"/universal/android/*.aab dist/android/; \
	cp "$$tmp"/universal/android/*.apk dist/android/; \
	for spec in arm64:arm64-v8a arm:armeabi-v7a amd64:x86_64; do \
		arch="$${spec%%:*}"; abi="$${spec##*:}"; \
		$(GO) tool mygo build -platform "android/$$arch" -o "$$tmp/$$arch"; \
		for apk in "$$tmp/$$arch"/android/*.apk; do \
			cp "$$apk" "dist/android/$$(basename "$$apk" .apk)-$$abi.apk"; \
		done; \
	done

dev-android: ## Android 开发模式
	GOFLAGS=-tags=no_default_driver MYGO_LDFLAGS=-checklinkname=0 $(GO) tool mygo dev -platform android
