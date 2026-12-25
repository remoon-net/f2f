PNPM ?= pnpm
GO ?= go
NFPM ?= $(GO) tool nfpm
VERSION ?= 0.5.3
export VERSION

define android_pass
password="$$MYGO_ANDROID_KEYSTORE_PASSWORD"; \
if [ -z "$$password" ]; then \
	printf "Android keystore 密码: "; \
	if [ -t 0 ]; then stty -echo; fi; \
	read -r password; \
	if [ -t 0 ]; then stty echo; fi; \
	echo; \
fi
endef

define android_password_capture
password="$(MYGO_ANDROID_KEYSTORE_PASSWORD)"; \
if [ -z "$$password" ]; then \
	printf "Android keystore 密码: " >&2; \
	if [ -t 0 ]; then stty -echo; fi; \
	IFS= read -r password; \
	if [ -t 0 ]; then stty echo; fi; \
	echo >&2; \
fi; \
printf '%s' "$$password"
endef

# android 目标先读一次密码并导出到本次 make 调用，确保同一命令行的
# `make android packages` 中桌面安装包也按正式名称/包名构建。
ifneq ($(filter android,$(MAKECMDGOALS)),)
ifeq ($(MYGO_ANDROID_KEYSTORE_PASSWORD),)
MYGO_ANDROID_KEYSTORE_PASSWORD := $(shell $(call android_password_capture))
endif
export MYGO_ANDROID_KEYSTORE_PASSWORD
endif

define android_build_universal
set -e; $(call android_pass); \
mkdir -p dist/android; \
tmp="$$(mktemp -d)"; \
trap 'rm -rf "$$tmp"' EXIT INT TERM; \
MYGO_ANDROID_KEYSTORE_PASSWORD="$$password" GOFLAGS="-tags=no_default_driver" MYGO_LDFLAGS="-checklinkname=0" \
$(GO) tool mygo build -platform android -o "$$tmp/universal"; \
cp "$$tmp"/universal/android/*.aab "$$tmp"/universal/android/*.apk dist/android/
endef

define android_build_abi
set -e; $(call android_pass); \
mkdir -p dist/android; \
rm -f "dist/android/"*-$(2).apk; \
tmp="$$(mktemp -d)"; \
trap 'rm -rf "$$tmp"' EXIT INT TERM; \
MYGO_ANDROID_KEYSTORE_PASSWORD="$$password" GOFLAGS="-tags=no_default_driver" MYGO_LDFLAGS="-checklinkname=0" \
$(GO) tool mygo build -platform android/$(1) -o "$$tmp/$(1)"; \
for apk in "$$tmp/$(1)"/android/*.apk; do \
	cp "$$apk" "dist/android/$$(basename "$$apk" .apk)-$(2).apk"; \
done
endef

.PHONY: help install web run test build vet check packages linux linux-headless windows android android-clean android-universal android-arm64 android-arm android-amd64 dev-android

help: ## 显示可用目标
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "%-18s %s\n", $$1, $$2}'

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

linux: linux-headless ## 构建 Linux deb 安装包（桌面 + headless）
	$(GO) tool mygo build -platform linux/amd64

linux-headless: web ## 构建 Linux headless deb 安装包
	mkdir -p dist/linux-headless-amd64
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GO) build -trimpath -ldflags='-s -w -X github.com/egoist/mygo.packageName=we-local -X github.com/egoist/mygo.packageVersion=$(VERSION) -X github.com/egoist/mygo.packageIdentifier=net.remoon.we' -o dist/linux-headless-amd64/we-local-headless .
	$(NFPM) package -f packaging/nfpm-headless.yaml -p deb -t "dist/linux-headless-amd64/we-local-headless_$(VERSION)_amd64.deb"

windows: web ## 构建 Windows 安装程序
	$(GO) tool mygo build -platform windows/amd64

android: android-clean ## 构建 Android 签名包（按 ABI 拆分的 APK，交互输入密码）
	@set -e; $(call android_pass); \
	MYGO_ANDROID_KEYSTORE_PASSWORD="$$password" $(MAKE) android-arm64 android-arm android-amd64

android-clean:
	@rm -f dist/android/*.apk dist/android/*.aab

android-universal: web ## 构建 Android 通用 APK/AAB
	@$(call android_build_universal)

android-arm64: web ## 构建 Android arm64-v8a APK
	@$(call android_build_abi,arm64,arm64-v8a)

android-arm: web ## 构建 Android armeabi-v7a APK
	@$(call android_build_abi,arm,armeabi-v7a)

android-amd64: web ## 构建 Android x86_64 APK
	@$(call android_build_abi,amd64,x86_64)

dev-android: ## Android 开发模式
	GOFLAGS=-tags=no_default_driver MYGO_LDFLAGS=-checklinkname=0 $(GO) tool mygo dev -platform android
