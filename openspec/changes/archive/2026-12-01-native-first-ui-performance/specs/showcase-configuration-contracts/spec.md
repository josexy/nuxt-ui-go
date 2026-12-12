# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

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
