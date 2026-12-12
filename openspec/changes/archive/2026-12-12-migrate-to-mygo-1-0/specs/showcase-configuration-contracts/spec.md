# Spec Delta

## MODIFIED Requirements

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
