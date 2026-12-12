# showcase-configuration-contracts Specification

## Purpose
确保 Gallery 与组件网站准确展示 Go 组件的能力，使参数说明、允许值、实时预览和可复制程序相互一致，用户能看出一次配置的实际结果，而不会被共享选项类型或示例默认值误导。

## Requirements

### Requirement: 参数信息按实际组件解释
The website SHALL keep complete public API references and identify effective, inapplicable, conditional and native-extension fields for each component. Interactive editor coverage SHALL be explicit and distinct from reference coverage. Callbacks, reactive state, native objects or complex nested values can be reference/example-only, with a localized explanation. Removed fields SHALL not be advertised as accepted configuration.

#### Scenario: 共享类型用于两个组件
- **WHEN** two components share an option type whose field applies to only one
- **THEN** each reference explains that component's actual behavior and configuration remains isolated

#### Scenario: 相同枚举具有不同适用范围
- **WHEN** an editor offers a style enumeration with component-specific support
- **THEN** unsupported values are not advertised as effective and native extensions are identified

#### Scenario: 条件生效字段
- **WHEN** a field requires a particular mode
- **THEN** its applicability is explained and an interactive control is disabled until the condition is satisfied

#### Scenario: A callback is configured only in Go
- **WHEN** a visitor reads a callback or native state field without a supported interactive editor
- **THEN** the reference shows its type, purpose and an appropriate Go example or usage guidance
- **AND** the page does not imply that a nonfunctional editor can configure it

### Requirement: 配置在预览和复制程序中等价
Supported editor values, the live preview and copied program SHALL share equivalent effective configuration, preserving unset, false, zero and cleared values. Invalid or unsupported overrides SHALL explain the error, preserve the last valid preview and disable copying stale code. Reactive item publication SHALL occur at initialization or a real data change, not every unrelated update. Asynchronous examples SHALL own their cleanup.

#### Scenario: 显式关闭默认行为
- **WHEN** a visitor explicitly disables an editable default-enabled option
- **THEN** the preview and copied program express explicit false, and reset restores the example default

#### Scenario: 替换部分选中图标
- **WHEN** a visitor edits the supported mixed-state icon of a tri-state Checkbox
- **THEN** preview and copied configuration show the same icon
- **AND** the complete program compiles independently

#### Scenario: Submitted option data is not reset during rendering
- **WHEN** a choice example's user types, scrolls, selects or changes appearance
- **THEN** reactive data and selection remain persistent
- **AND** only an actual data-setup change publishes replacement collection data

#### Scenario: An asynchronous example is disposed
- **WHEN** a visitor resets an application-owned remote-search or Tree-loading example, switches away or closes the native example
- **THEN** pending work is cancelled and obsolete results cannot update another instance
- **AND** copied code includes equivalent application-owned cleanup without retired library query/lazy-load schedulers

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
Examples and bilingual references SHALL show current reactive data and notification contracts, supported native alternatives and actual limits. Performance claims SHALL distinguish data publication, selection snapshots, settled updates, search and animation. Website datasets SHALL stay bounded; native/headless fixtures SHALL carry stress evidence. Removed behavior SHALL have a migration explanation rather than a nonfunctional control.

#### Scenario: Table notification migration
- **WHEN** an example replaces a retired selection-only callback with combined OnChange
- **THEN** both languages explain cursor and layout notifications
- **AND** selection enumeration occurs only where the example needs the selected values

#### Scenario: Large-data evidence and website samples
- **WHEN** a 100,000-row benchmark is documented beside a small interactive example
- **THEN** its environment and workload are identified separately
- **AND** the website sample demonstrates the API without claiming desktop stress validation

#### Scenario: A removed gesture has an alternative
- **WHEN** a Drawer or Carousel page is migrated
- **THEN** both languages demonstrate its supported buttons, keys or controlled state and explain the removed gesture behavior
- **AND** its copied program contains no retired snap or drag options
