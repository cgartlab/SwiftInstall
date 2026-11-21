# SwiftInstall — 构建与打包
# 用法：make app       生成 dist/SwiftInstall.app（本地可用，ad-hoc 签名）
#       make cli       只构建 CLI 二进制（不含原生窗口）

VERSION := $(shell cat VERSION)
APP     := dist/SwiftInstall.app
BIN     := $(APP)/Contents/MacOS/SwiftInstall
TAGS    := desktop,production

.PHONY: app cli tokens clean

app:
	@mkdir -p "$(APP)/Contents/MacOS" "$(APP)/Contents/Resources"
	go build -tags $(TAGS) -ldflags "-s -w -X main.Version=$(VERSION)" -o "$(BIN)" ./cmd/sis/
	@cp packaging/macos/Info.plist "$(APP)/Contents/Info.plist"
	@cp packaging/macos/appicon.icns "$(APP)/Contents/Resources/appicon.icns"
	@printf 'APPL????' > "$(APP)/Contents/PkgInfo"
	@codesign --force --deep --sign - "$(APP)"
	@echo "built: $(APP)  ($$(du -sh $(APP) | cut -f1))"

cli:
	go build -ldflags "-s -w -X main.Version=$(VERSION)" -o dist/sis ./cmd/sis/

tokens:
	go run ./cmd/sis toollist tokens

clean:
	rm -rf dist
