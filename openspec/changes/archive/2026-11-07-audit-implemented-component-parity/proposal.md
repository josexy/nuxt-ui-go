# Proposal

## Why

现有 73 个 Go 组件与布局入口已有较多回归测试，但缺少逐组件、逐字段对应 Nuxt UI v4 源码和官网的完整记录；共享 Options、示例配置和实际生效范围之间仍有差异。预查已确认 Checkbox 的图标能力缺失、选项组忽略项目图标，以及部分网站参数说明和 Chart 兼容性说明需要修正。

## What Changes

- 只复查当前实现的 73 个入口及相关函数，不新增尚未实现的 Nuxt 组件。每项分别核对参数、类型、默认值、枚举、事件、内容与样式部件、状态更新、键盘操作和布局，保存结论与证据，不能用抽查结果代替其他组件的检查。
- 以网站依赖锁定的 Nuxt UI `v4.12.0` 发布提交 `b1053b8508078274326aa44bb322076ca135aedf` 为兼容基线；本地源码快照 `200b0bfb7a5666c870742f3f43c83cf09234aed9` 和 2026-11-05 的官网文档作为补充。三者不一致时分别记录，不把发布后的新增内容直接当作既有版本缺陷。
- 补齐已确认的选择控件图标行为：三态自定义图标、隐藏指示器时的标签图标，以及 CheckboxGroup、RadioGroup 的项目图标。保持选择状态、焦点、禁用状态和回调次数正确。
- 逐项处理参数缺失、错误实现、未生效字段和界面差异；区分有意的原生扩展、应用侧映射及平台限制。保留现有公开 API 的兼容性，不因上游没有同名字段就删除 Go API。
- 网站保留完整公开字段信息，同时按实际组件说明字段是否生效、适用条件和有效值，解决类型别名导致 Checkbox、Switch、RadioGroup 参数混用的问题。
- 每项代码修正同时更新 Gallery 场景、website 共享示例、参数说明、中英文文档和可复制 Go 程序；仅有说明变化时同步相关文档。更正 Chart 的上游参考说明。
- 使用现有测试与生成流程验证，补充能够复现具体问题的回归；交互和布局变更检查 Go 渲染结果与原生 Gallery 操作。根据 2026-11-05 的用户调整，不再进行官网或本地网站的浏览器验证；官网参数资料仍与固定源码逐项核对，网站仍同步更新并执行检查、构建。

## Capabilities

### New Capabilities

- `choice-control-semantics`: Checkbox、CheckboxTri、CheckboxGroup、RadioGroup 和 Switch 的图标、选择状态及有效参数约定。
- `component-reference-contracts`: 已实现组件与指定 Nuxt UI 版本的逐项对应关系、差异分类及可核验的兼容性说明。
- `showcase-configuration-contracts`: Gallery、website 参数编辑器、实时预览、双语说明和完整 Go 示例之间的一致性。

### Modified Capabilities

无。当前 `openspec/specs/` 尚无现有能力规范。

## Impact

- 实现涉及根包组件文件，首批明确修正点在 `controls.go`、`advanced_inputs.go`；其余组件按 `design.md` 的 73 项清单逐个判定，避免一次改写所有文件。
- 展示涉及 `internal/gallery/pages_*.go`、`internal/showcase/catalog.json`、`api-notes.json`、字段元数据与网站消费代码；只修改源文件，再生成需要跟踪的 Go 输出。
- 文档涉及 `docs/`、共享示例中英文说明及必要的 `CHANGELOG.md`。新增内置消息同时更新两个语言目录。
- 沿用 Go `1.27.3`、MyGo `v0.7.4` 和现有网站依赖；不升级依赖，不改上游 Vue 仓库，不提交、推送或发布。
- 提案阶段已完成目录、公开字段和官网 API 资料核对；后续实施进度以 tasks.md 和逐组件记录为准，不能将预查或部分组件的结果表述为 73 项全量复查通过。
