# component-reference-contracts Specification

## Purpose
让使用者能够逐项了解现有 Go 组件与指定版本 Nuxt UI 的对应关系，明确哪些参数和行为已经实现、哪些通过原生方式表达、哪些仍有差异，并能追溯相关结论的来源和验证范围。

## Requirements

### Requirement: 已实现组件拥有独立的对应记录

组件参考 SHALL 覆盖已实现目录中的每一个入口及其相关公开函数。每项必须独立记录 Go 入口、上游组件、版本和提交、官网地址、查询日期及复查状态，不得将分组抽查视为逐项完成。

#### Scenario: 一个页面包含多个公开函数

- **WHEN** 某个入口同时提供单值和范围函数，或普通和三态函数
- **THEN** 对应记录分别说明这些函数的值模型、参数及行为，并归于同一组件入口

#### Scenario: 上游存在尚未实现的组件

- **WHEN** 上游目录包含当前 Go 目录没有的组件
- **THEN** 本次复查清单不将其列为需要新增实现的组件
- **AND** 当前目录的任何已实现入口都不会因此被省略

### Requirement: 字段和能力双向对应

每个组件的对应记录 SHALL 同时覆盖上游参数、继承参数、事件、内容插槽和主题部件，以及 Go 公开参数、嵌入字段、枚举、状态和构建回调。名称相似不能代替类型、默认值、条件和行为的核对。

#### Scenario: Go 没有同名参数但已有等价入口

- **WHEN** 上游通过受控值或默认值参数提供状态，而 Go 通过持久数据指针和应用初始化提供等价行为
- **THEN** 记录标注实际映射及其限制，不重复要求添加无意义的同名参数

#### Scenario: 公开字段存在但未被当前组件使用

- **WHEN** Go 组件的选项类型带有当前组件未读取的字段
- **THEN** 记录明确标注未生效及影响范围，不将可编译或可编辑视为已实现行为

#### Scenario: 比较有效默认值

- **WHEN** 上游默认值来自主题或父级上下文，Go 选项具有未设置状态
- **THEN** 对应记录分别说明有效默认值、继承顺序与显式 false 或 0 的行为
- **AND** 示例自行设置的值不会被描述为组件默认值

### Requirement: 差异具有明确分类和处理结论

差异记录 SHALL 区分缺失能力、错误行为、未生效字段、原生扩展、等价映射、平台限制和版本差异。可以在现有原生模型内补齐的缺失或错误必须列出修复与验收要求；保留限制必须说明原因和应用可选方案。

#### Scenario: 上游没有 Go 扩展字段

- **WHEN** 某 Go 参数在上游不存在，但提供有意义且有效的原生行为
- **THEN** 文档标明其为原生扩展，并说明行为；不单凭上游缺少该字段就删除它

#### Scenario: 浏览器专属能力

- **WHEN** 上游能力依赖 DOM、CSS、浏览器表单提交或 Nuxt 路由
- **THEN** 文档说明原生对应方式或平台限制，不承诺完整 Vue API 兼容

#### Scenario: 核心交互存在可修正差异

- **WHEN** 发现现有组件的选择、输入、焦点、回调或布局行为偏离适用的上游约定，且没有已声明的合理原生限制
- **THEN** 该差异列为待修复，提供复现条件、预期结果和对应验收项，不能仅添加限制说明后视为完成

### Requirement: 版本依据和证据层级可追溯

组件参考 SHALL 将固定源码基线、官网当前文档、实际渲染及实际交互的证据分别记录。官网与源码不一致时必须展示差异和采用的依据；只读源码或页面文本不得标记为浏览器或原生交互验证通过。

#### Scenario: 官网新增但固定源码尚无该能力

- **WHEN** 官网 API 表出现固定版本没有的参数或版本提示
- **THEN** 记录标明版本差异，保留固定基线，不静默扩大当前版本的实现承诺

#### Scenario: 本次不要求浏览器操作验证

- **WHEN** 按用户于 2026-11-05 的调整执行本次逐组件复查
- **THEN** 官网参数资料和固定源码继续逐项核对，不执行官网或本地网站的浏览器交互
- **AND** 使用 Go 渲染与交互回归、原生 Gallery 和网站检查/构建记录适用的验收结果；未执行的浏览器操作不阻止任务完成，也不得记为通过

### Requirement: 兼容性说明反映实际实现和验证范围

Compatibility references SHALL match the current source baseline, Go implementation, and verified platforms, correcting obsolete framework references and limits. English and Simplified Chinese SHALL make equivalent claims. References SHALL distinguish native capabilities from nui defaults and retain reproduced limitations. Runtime versions SHALL come from go.mod. Component skill references SHALL omit library and runtime version records.

#### Scenario: 上游 Chart 使用 TanStack Charts
- **WHEN** documentation explains the Chart capability boundary of the current reference baseline
- **THEN** it uses the current upstream TanStack Charts reference and accurately lists Go capabilities and limits instead of relying on the obsolete Unovis reference

#### Scenario: 只完成部分平台验证
- **WHEN** a behavior has only been verified through Go test rendering and Windows native interaction
- **THEN** documentation claims only that scope and does not infer equivalent Linux, macOS, or screen-reader verification

#### Scenario: Native handles support explicit focus options
- **WHEN** an application keeps an Element while its owning component remains mounted
- **THEN** focus guidance documents `Element.Ref` and `Element.Focus` with independent `PreventScroll` and `FocusVisible` options
- **AND** it explains how ordinary programmatic focus preserves native visibility and how keyboard and pointer dismissal affect a component's return target
- **AND** behavioral guards check preserved scrolling, normal reveal and the actual keyboard indicator

#### Scenario: Native-only desktop builds
- **WHEN** an application checks platform requirements and the `mygo_nowebview` build tag
- **THEN** compatibility guidance identifies Windows, Linux and macOS support for the tag, the minimum macOS and GTK versions and the consequences for web views
- **AND** it distinguishes successful builds from observed desktop input, file dialogs and system IME behavior

#### Scenario: A known composition limitation remains reproducible
- **WHEN** cancelling IME composition over selected text still removes that text and undo restores it
- **THEN** the compatibility warning remains in the affected input references
- **AND** its behavioral guard identifies the documentation to update if the upstream behavior later changes

#### Scenario: Runtime features remain outside the wrapper scope
- **WHEN** the native runtime adds optional features that this upgrade does not expose or enable
- **THEN** documentation distinguishes native capability from the default wrapper behavior
- **AND** it does not advertise frozen-column support, enable column virtualization in existing examples, or add unrelated public option editors
- **AND** examples keep native table editing, tab dragging and scroll following disabled unless explicitly requested by application code

#### Scenario: Updated guidance reaches all generated references
- **WHEN** focus, Table appearance, popup, or native button guidance changes in authoritative documentation or showcase sources
- **THEN** the bilingual website, applicable copyable examples, and generated component skill references describe the same effective behavior
- **AND** component skill references omit version records, while website version metadata follows go.mod
- **AND** browser, headless, cross-build, and real native results remain separately identified

#### Scenario: A release changes only version metadata
- **WHEN** library or runtime versions change without changes to a component's API, behavior, examples, or guidance
- **THEN** regenerating its skill reference produces unchanged content
- **AND** the skill directs consumers to their application's module selection and API documentation for compatibility checks
