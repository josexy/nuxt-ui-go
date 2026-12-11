# tree-selection-summaries Specification

## Purpose
Avoid unnecessary whole-tree selection analysis while keeping custom row content, linked selection, and transitions between selection modes correct.

## Requirements

### Requirement: Custom content alone does not require descendant analysis

Tree SHALL compute descendant-based mixed state only when multiple selection with propagation or bubbling requires it. Supplying Build, BuildLeading, or BuildTrailing alone SHALL not trigger full-tree selection traversal. In single-selection or unlinked mode, custom content SHALL observe Indeterminate=false.

#### Scenario: Custom content on a collapsed large tree
- **WHEN** a tree has 100,000 loaded collapsed descendants, custom content, and no selection linking
- **THEN** changing one selection does not traverse those descendants to compute mixed state
- **AND** the custom root row receives Indeterminate=false

### Requirement: Disabling linked selection clears derived state

Switching between single selection, unlinked multiple selection, propagation, and bubbling SHALL invalidate the relevant derived state. Leaving linked selection SHALL clear stale mixed-state information before custom content is built. A later return to linked mode SHALL recompute the appropriate summary from current nodes and selection.

#### Scenario: Mixed parent becomes an unlinked row
- **WHEN** one of two children is selected under bubbling and the caller switches to single or unlinked selection
- **THEN** the parent's next custom row receives Indeterminate=false
- **AND** the mode change emits no synthetic user selection callback

#### Scenario: Restore linking after data changes
- **WHEN** linking is disabled, data or selection changes, and propagation or bubbling is enabled again
- **THEN** the first linked build derives mixed state from the new loaded data
- **AND** no cached summary from the previous mode is reused incorrectly

### Requirement: Tree identity and interaction survive optimization

The existing Tree architecture SHALL retain its stable-ID selection, separate active highlight, disabled-node rules, cancellation handlers, keyboard navigation, and lazy-load tickets. Virtual row construction SHALL remain bounded by visible rows. Costs of expanded-ID reconciliation and linked-selection reconciliation SHALL be documented rather than described as unconditionally O(1).

#### Scenario: Cancel selection while expanding
- **WHEN** a node selection handler cancels selection or replaces the node set
- **THEN** selection and expansion follow the established independent cancellation and identity rules
- **AND** optimization does not expand a replacement node using a stale event

#### Scenario: Collapse during a load
- **WHEN** a lazy load completes after its branch is collapsed, replaced, or disposed
- **THEN** the stale completion is rejected
- **AND** reopening can start a current request without accepting the previous ticket

#### Scenario: Many open branches and selected keys
- **WHEN** performance is measured with many distinct expanded branches or many selected keys
- **THEN** the report separates those reconciliation costs from the number of rows built
- **AND** a benchmark with only one open parent is not presented as proof of constant cost for every tree shape
