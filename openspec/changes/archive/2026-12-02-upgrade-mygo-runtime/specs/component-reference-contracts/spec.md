# Spec Delta

## MODIFIED Requirements

### Requirement: 兼容性说明反映实际实现和验证范围

Compatibility references SHALL match the current source baseline, Go implementation, and verified platforms, correcting obsolete framework references and limits. English and Simplified Chinese SHALL make equivalent claims. References SHALL distinguish native capabilities from nui defaults and retain reproduced limitations. Runtime versions SHALL come from go.mod. Component skill references SHALL omit library and runtime version records.

#### Scenario: 上游 Chart 使用 TanStack Charts
- **WHEN** documentation explains the Chart capability boundary of the current reference baseline
- **THEN** it uses the current upstream TanStack Charts reference and accurately lists Go capabilities and limits instead of relying on the obsolete Unovis reference

#### Scenario: 只完成部分平台验证
- **WHEN** a behavior has only been verified through Go test rendering and Windows native interaction
- **THEN** documentation claims only that scope and does not infer equivalent Linux, macOS, or screen-reader verification

#### Scenario: Native handles support explicit focus options
- **WHEN** the pinned native runtime supports Handle.FocusWith with PreventScroll
- **THEN** focus guidance documents how applications explicitly preserve the current scroll offset
- **AND** it distinguishes that capability from the unchanged ordinary focus restoration performed by component ReturnFocus options
- **AND** compatibility guards exercise focus and scroll behavior rather than assuming the unchanged Handle.Focus signature proves that no option-capable API exists

#### Scenario: A known composition limitation remains reproducible
- **WHEN** cancelling IME composition over selected text still removes that text and undo restores it
- **THEN** the compatibility warning remains in the affected input references
- **AND** its behavioral guard identifies the documentation to update if the upstream behavior later changes

#### Scenario: Runtime features remain outside the wrapper scope
- **WHEN** the native runtime adds optional features that this upgrade does not expose or enable
- **THEN** documentation distinguishes native capability from the default wrapper behavior
- **AND** it does not advertise frozen-column support, enable column virtualization in existing examples, or add unrelated public option editors

#### Scenario: Updated guidance reaches all generated references
- **WHEN** focus, Table appearance, popup, or native button guidance changes in authoritative documentation or showcase sources
- **THEN** the bilingual website, applicable copyable examples, and generated component skill references describe the same effective behavior
- **AND** component skill references omit version records, while website version metadata follows go.mod
- **AND** browser, headless, cross-build, and real native results remain separately identified

#### Scenario: A release changes only version metadata
- **WHEN** library or runtime versions change without changes to a component's API, behavior, examples, or guidance
- **THEN** regenerating its skill reference produces unchanged content
- **AND** the skill directs consumers to their application's module selection and API documentation for compatibility checks
