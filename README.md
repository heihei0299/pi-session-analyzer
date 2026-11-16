# Token Analyzer

Go-only CLI、本地 Web 面板和 MyGo 原生 UI 桌面 App，用于分析 Pi 与 Codex 会话中的 token 消耗。支持总量、会话、请求三个统计窗口，按模型、目录和时间筛选，并导出 JSON / CSV。CLI 与 Web 面板为单二进制运行，无需 Node.js；桌面 App 由 MyGo 直接绘制界面，同样不启动 webview。

OpenCode 云端用量工具已拆分为 [OpenCode Analyzer](https://github.com/heihei0299/opencode-analyzer)。

## 安装

CLI 需要 Go 1.23+；桌面 App 需要 Go 1.27.3+（MyGo v0.9.2 的要求）。

~~~sh
go install ./cmd/token-analyzer
~~~

在仓库中构建：

~~~sh
make build            # CLI → dist/token-analyzer
make release          # CLI 跨平台产物
make desktop          # 桌面 App → desktop/build/<os>-<arch>/
make desktop-test     # 桌面 App 的无头视图测试
~~~

## 使用

~~~sh
token-analyzer totals
token-analyzer sessions --source codex --codex-dir ~/.codex --format json
token-analyzer totals --by model --since 2026-07-01 --until 2026-08-31
token-analyzer totals --watch --interval 1000
token-analyzer serve
~~~

`serve` 默认在 `http://127.0.0.1:50080/` 启动 Web 面板。可用 `--dir` 指定 Pi 会话目录，`--codex-dir` 指定 Codex 目录，`--db` 指定 ledger；Codex 目录也可由 `CODEX_HOME` 设置。

常用选项：

- `--source pi|codex|all` 选择数据源（默认 `pi`）。
- `--format table|json|csv` 选择输出格式。
- `--model`、`--cwd`、`--since`、`--until` 筛选结果。
- `--by model|cwd|model,cwd` 和 `--period day|week|month` 用于总量汇总。

| 数据源 | 支持 |
| --- | --- |
| Pi | 所有统计窗口、Web 面板、会话详情和重命名 |
| Codex | 总量与会话统计；不支持请求窗口、会话详情或重命名 |
| `all` | 合并可用的总量和会话数据；请求窗口和会话管理不可用 |

总 token 按 `input + cacheRead + output` 计算；Pi fork 会话的复制历史会去重。Codex 数据没有美元定价时标记为未定价。Pi 数据库绑定到一个会话根目录；分析不同根目录时请使用独立的 `--db`。

完整统计口径、安全边界和架构决策见 [`doc/audit/`](doc/audit/) 与 [`doc/adr/`](doc/adr/)。

## 桌面 App（MyGo 原生 UI）

`desktop/` 是独立 Go 子模块，用 [MyGo](https://github.com/egoist/mygo) v0.9.2 的原生 UI（`ui` 包）重写同一套 ledger 视图。产物为 `token-analyzer-desktop`（与 CLI 的 `token-analyzer` 区分）：窗口、表格、排序、分页、分组、详情与重命名都由 Go 绘制，无需 Bun/Node，也不需要 WebKitGTK。

~~~sh
go -C desktop tool mygo dev     # 开发（改 .go 自动重建/重启）
go -C desktop tool mygo build   # 打包到 desktop/build/<os>-<arch>/
~~~

运行时 Linux 需要 GTK 3；应用与 CLI、`serve` 共用同一个 ledger，桌面 App 是主界面，`serve` Web 面板保留为兼容入口。桌面 App 覆盖：总览指标卡与 token tape、按模型/项目/日期分组、会话明细与请求明细（服务端排序与分页）、会话管理（分组列表、详情、重命名）、JSON/CSV 导出、自动刷新（5s/30s/5min）与目录变更自动同步。请求明细、会话详情与重命名仅覆盖 Pi 会话，与 Web 面板一致。命令行 `--dir/--codex-dir/--db/--source` 可覆盖本次运行的配置，其余设置保存在应用用户目录的 `settings.json`。
