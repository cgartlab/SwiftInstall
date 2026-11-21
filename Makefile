# SwiftInstall — 构建与打包
# 用法：make app       生成 dist/SwiftInstall.app（本地可用，ad-hoc 签名）
#       make cli       只构建 CLI 二进制（不含原生窗口）

VERSION ?= $(shell cat VERSION)
ARCH    ?= $(shell uname -m | sed 's/x86_64/amd64/')
VER_NUM := $(patsubst v%,%,$(VERSION))
APP     := dist/SwiftInstall.app
BIN     := $(APP)/Contents/MacOS/SwiftInstall
TAGS    := desktop,production

.PHONY: app cli dmg site site-og tokens links verify preflight rehearse simulate-release verify-release clean

app:
	@mkdir -p "$(APP)/Contents/MacOS" "$(APP)/Contents/Resources"
	go build -tags $(TAGS) -ldflags "-s -w -X main.Version=$(VERSION)" -o "$(BIN)" ./cmd/sis/
	@sed 's/__VERSION__/$(VER_NUM)/g' packaging/macos/Info.plist.in > "$(APP)/Contents/Info.plist"
	@cp packaging/macos/appicon.icns "$(APP)/Contents/Resources/appicon.icns"
	@printf 'APPL????' > "$(APP)/Contents/PkgInfo"
	@codesign --force --deep --sign - "$(APP)"
	@echo "built: $(APP)  ($$(du -sh $(APP) | cut -f1))"

cli:
	go build -ldflags "-s -w -X main.Version=$(VERSION)" -o dist/sis ./cmd/sis/

dmg: app
	@rm -rf dist/dmgroot && mkdir -p dist/dmgroot
	@cp -R "$(APP)" dist/dmgroot/
	@cp packaging/macos/INSTALL.txt "dist/dmgroot/如何打开.txt"
	@ln -s /Applications dist/dmgroot/Applications
	@hdiutil create -volname "SwiftInstall $(VERSION)" -srcfolder dist/dmgroot \
	  -ov -format UDZO "dist/SwiftInstall-$(VERSION)-$(ARCH).dmg" >/dev/null
	@rm -rf dist/dmgroot
	@echo "built: dist/SwiftInstall-$(VERSION)-$(ARCH).dmg ($$(du -h dist/SwiftInstall-$(VERSION)-$(ARCH).dmg | cut -f1))"

verify-release:
	@if [ -z "$(TAG)" ]; then echo '用法: make verify-release TAG=v0.4.1'; exit 2; fi
	./scripts/verify-release.sh "$(TAG)" --download

# 生成公开清单站。带 base-url 与固定日期，避免抹掉 canonical / 产物跨日 diff。
BASE_URL ?= https://cgartlab.com/catalog
# 固定默认日期：跨日重跑不再产生全量 diff；需要新日期时显式传 SITE_NOW=YYYY-MM-DD。
SITE_NOW ?= 2026-11-21
site:
	go run ./cmd/sis toollist site --out docs/catalog --base-url "$(BASE_URL)" --now "$(SITE_NOW)"

site-og:
	@if [ -z "$(CHROME)" ]; then echo '用法: make site-og CHROME=/path/to/chrome'; exit 2; fi
	go run ./cmd/sis toollist site --out docs/catalog --base-url "$(BASE_URL)" --now "$(SITE_NOW)" --og-image --chrome "$(CHROME)"

# 一次跑完本地能验证的所有门禁（不联网的那部分）。
verify:
	go build ./...
	go vet ./...
	go test -race -count=1 ./...
	bash scripts/regression.sh
	go run ./cmd/sis toollist verify --all --strict
	go run ./cmd/sis toollist lint --all
	bash scripts/check-docs.sh
	python3 scripts/i18n-check.py
	python3 scripts/check-contrast.py
	python3 scripts/check-site.py

# 干净环境演练：克隆到临时目录，跑 verify + simulate-release + preflight。
rehearse:
	./scripts/rehearse-release.sh "$(VERSION_OVERRIDE)"

# 本地模拟发布流水线：交叉编译 + dmg + 校验和格式 + 用户校验命令。
simulate-release:
	./scripts/simulate-release.sh "$(VERSION_OVERRIDE)"

preflight:
	@if [ -z "$(V)" ]; then echo '用法: make preflight V=0.5.0'; exit 2; fi
	./scripts/preflight-release.sh "$(V)"

# 逐个访问清单里的官网，报告死链与可疑跳转。
links:
	python3 scripts/check-homepages.py

tokens:
	go run ./cmd/sis toollist tokens

clean:
	rm -rf dist
