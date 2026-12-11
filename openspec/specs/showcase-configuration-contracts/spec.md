# showcase-configuration-contracts Specification

## Purpose
确保 Gallery 与组件网站准确展示 Go 组件的能力，使参数说明、允许值、实时预览和可复制程序相互一致，用户能看出一次配置的实际结果，而不会被共享选项类型或示例默认值误导。

## Requirements

### Requirement: 参数信息按实际组件解释

网站 SHALL 保留公开字段的完整参考，并按当前组件标明有效字段、不适用字段、条件生效字段和原生扩展。共享 Go 类型不得使一个组件继承另一个组件的错误说明或可用能力承诺。

#### Scenario: 共享类型用于两个组件

- **WHEN** 用户在 Checkbox 和 Switch 页面查看同名加载字段
- **THEN** Checkbox 显示不适用说明，Switch 显示加载及禁止切换的有效行为说明
- **AND** 两页的配置不会互相污染

#### Scenario: 相同枚举具有不同适用范围

- **WHEN** 参数面板展示单个 Checkbox 与 CheckboxGroup 的样式选项
- **THEN** 标明单个 Checkbox 的表格式样式为原生扩展，CheckboxGroup 的表格式样式为与上游对应的能力
- **AND** 无效值不被描述为可用的上游标准选项

#### Scenario: 条件生效字段

- **WHEN** 某字段只在特定模式下生效，用户切换该模式
- **THEN** 参数说明明确显示适用条件，预览结果符合当前模式，不暗示未生效的配置已经应用

### Requirement: 配置在预览和复制程序中等价

The option editor, live preview, and complete copyable Go program SHALL use equivalent effective configuration and preserve unset, explicit false, explicit zero, and cleared values. Invalid input SHALL report a specific error, preserve the last valid preview, and prevent copying stale configuration. Persistent data submission and selection updates SHALL occur at initialization or an actual data change, not on every view build.

#### Scenario: 显式关闭默认行为
- **WHEN** the user explicitly sets a default-enabled option to false
- **THEN** the preview disables that behavior and the copied program expresses explicit false
- **AND** resetting the option restores the default

#### Scenario: 替换部分选中图标
- **WHEN** the user replaces a tri-state checkbox's mixed-state icon
- **THEN** the preview shows the new icon and the copied program contains equivalent public configuration
- **AND** that program compiles and runs independently

#### Scenario: Submitted option data is not reset during rendering
- **WHEN** a choice example uses an explicit state API and the user types, scrolls, selects, or changes appearance
- **THEN** the preview and copied program keep persistent component and selection state
- **AND** the data setter runs only for initialization or a changed data configuration

#### Scenario: An asynchronous example is disposed
- **WHEN** the user switches examples, resets a preview, or closes the native example
- **THEN** pending search jobs are cancelled and obsolete results cannot update the replacement example
- **AND** the copied program includes the equivalent lifecycle cleanup

### Requirement: 修复有对应的可操作展示

组件的 API、行为、默认值或外观发生修正时，Gallery 和 website SHALL 提供能够操作并观察该结果的对应场景。仅在页面上列出参数名不足以展示行为；没有相关展示变化时必须记录具体原因。

#### Scenario: 隐藏指示器的图标修复

- **WHEN** Checkbox 支持隐藏指示器后的标签图标
- **THEN** Gallery 与网站都能展示显式图标、无图标和状态切换，用户可以观察布局及选中结果

#### Scenario: 选项组项目图标修复

- **WHEN** 选项组支持项目图标
- **THEN** 两处展示均包含不同项目图标和选择操作，展示值与实际回调结果一致

#### Scenario: 只更正兼容性说明

- **WHEN** 修改仅纠正上游框架名称且没有改变 Go 行为
- **THEN** 相关说明得到同步，不虚构代码或交互变化，记录无需新增交互场景的原因

### Requirement: 双语说明与组件默认值保持一致

组件用途、参数说明、操作步骤、限制及复制示例 SHALL 在中文和英文中表达相同能力。中文使用自然、明确的完整技术词汇；示例配置与组件默认值必须区分，控件名称和操作结果应与实际界面一致。

#### Scenario: 示例使用非默认配置

- **WHEN** 示例启用卡片样式或关闭默认行为
- **THEN** 文档说明这是示例配置，API 参考仍展示组件实际默认值

#### Scenario: 补充原生限制

- **WHEN** 某组件确认存在与浏览器不同的原生限制
- **THEN** 两种语言都说明同一限制及可行替代方式，不用模糊措辞代替能力边界

### Requirement: 交互验收有可观察结果

Verification records SHALL include input steps, expected state, observed results, and environment. Interaction or layout changes SHALL be checked through rendering and actual operations; decoding options, compiling an example, or displaying a first frame is insufficient. Each change SHALL follow current repository browser and native requirements unless the user explicitly narrows that change's scope; historical audit exemptions do not carry forward.

#### Scenario: 参数可编辑但不产生作用
- **WHEN** a field labeled effective can be configured and compiled but does not produce its documented display, state, or event result
- **THEN** verification fails until implementation or applicability documentation is corrected and checked again

#### Scenario: 原生能力无法在网页验证
- **WHEN** a check involves a system file dialog, input method, or screen reader
- **THEN** the record uses the target native environment for that claim
- **AND** an unavailable native check remains unverified rather than being replaced by a Canvas preview

#### Scenario: A later implementation follows a historical audit
- **WHEN** component code changes after an audit that explicitly waived browser interactions
- **THEN** the old waiver does not exempt the new change from current website checks/builds and affected browser interactions
- **AND** native behavior and browser-preview behavior are reported separately

### Requirement: Native performance migrations are demonstrated explicitly

Examples and bilingual references SHALL show the revised data and notification contracts, native alternatives, and actual limits. Performance claims SHALL distinguish option submission, selected-value snapshots, steady rendering, search, and animation. Website datasets SHALL keep their existing bounded editor limits; native/headless fixtures SHALL carry large stress datasets.

#### Scenario: Table notification migration
- **WHEN** an example replaces the retired selection-only callback with the native combined change callback
- **THEN** both languages explain that cursor and layout changes also trigger it
- **AND** selection enumeration is shown only where the example actually needs the selected values

#### Scenario: Large-data evidence and website samples
- **WHEN** documenting a 100,000-row benchmark alongside an interactive website example
- **THEN** the benchmark identifies its native/headless environment and workload
- **AND** the website example demonstrates the same API with bounded data rather than claiming that its small Canvas sample validates desktop stress performance
