# Round 40 · Playbook 内容审计（按官方文档）

> 日期：2026-11-21

## 方法

从 13 份清单里抽 10 组平替 Playbook，分给两个独立审计员，**只读**，逐条对照官方文档
（产品页、帮助中心、Homebrew Cask API、winget-pkgs、许可证文件），每条结论必须带 URL。
找不到证据的标"无法核实"，不允许猜。

抽样覆盖：截图（CleanShot→Capso / Shottr）、启动器（Alfred→Raycast）、视频转码
（AME→HandBrake）、窗口管理（Magnet→Rectangle）、密码（1Password→KeePassXC）、
修图（Lightroom→RawTherapee）、会议（Zoom→Jitsi）、办公（Office→LibreOffice）、压缩（WinRAR→7-Zip）。

## 查出并修正的事实错误

| # | 位置 | 错误 | 修正 |
|---|---|---|---|
| 1 | Raycast 步骤 2 | 把 Clipboard History / Window Management / Script Commands 说成要去 **Store 安装** | 它们是内置核心命令，改为在 Settings 启用并绑热键 |
| 2 | Raycast 数据保真 | 说"主题需重建"，未提自定义主题是 **Pro 专属** | 补：免费版只能用内置主题 |
| 3 | Shottr `license: free` | 实为免费可用 + 付费激活（pay-what-you-want） | 改 `freemium`，加 `version_note` 说明上传/外观需激活 |
| 4 | Shottr 数据保真 | "CleanShot 的云上传没有对应物"不成立 | Shottr 有 S3 兼容上传（需激活） |
| 5 | Jitsi 数据保真 | "公共实例不提供…需要自建 Jibri 才能录制" | 公共实例关闭云录制，但**本地录制可用**；Jibri 只用于自建实例的云端/RTMP |
| 6 | Jitsi 步骤 2 | "输入房间名即可开会" | 公共实例要求**发起者登录**，参会者点链接即可 |
| 7 | Handbrake 标识 | `brew: handbrake` 是非规范旧 token | 改 `handbrake-app`；`toollist tokens` 复检 252 + 52 全通过 |
| 8 | RawTherapee 三处引用 | `rawpedia.rawtherapee.com` 已变成空目录（404） | 换成 `rawtherapee.com` |

## 按证据软化的表述

- Capso：README 没有"4K"与 OCR 表述 → 删掉 4K 说法，步骤不再声称 OCR；
- Jitsi：电话拨入在公共实例配置里存在相关字段，不能断言"不提供" → 改为"随实例配置而定，不作承诺"。

## 未修的（无法核实，不构成错误）

- Alfred `.alfredworkflow` 的内部结构与"Snippets 可导出"——官方帮助未写；
- Mac 版 LibreOffice 对 SmartArt / 复杂合并表 / PPT 动画的逐项变形程度；
- CleanShot History 的具体右键菜单与云历史下载流程。

这些是经验描述，不是硬事实；若后续要收紧，应改为"通常/可能"这类限定语。

## 验证

```
sis toollist verify --all --strict   13 份清单 0 问题
sis toollist lint --all             0 错 0 警
sis toollist tokens                 brew 252 / winget 52 全通过
make site-og + check-site            站点产物同步，15 页完整
make verify                          全绿
```
