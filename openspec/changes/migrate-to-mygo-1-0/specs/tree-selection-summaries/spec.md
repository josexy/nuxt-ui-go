# Spec Delta

## REMOVED Requirements

### Requirement: Custom content alone does not require descendant analysis
**Reason**: Linked parent/child selection and descendant-derived mixed state are removed from the component contract; there is no mixed-selection analysis mode to optimize.
**Migration**: Render rows from their own selected/expanded state. Applications needing aggregate or mixed state compute and display it in their own content from application data.

### Requirement: Disabling linked selection clears derived state
**Reason**: Propagation and bubbling modes and their cached summaries are removed.
**Migration**: Use independent single or multiple selection. If an application requires cascading selection, compute the chosen keys in application code; remove PropagateSelect and BubbleSelect options and dependencies on component-derived mixed state.

## MODIFIED Requirements

### Requirement: Tree identity and interaction survive optimization
Tree SHALL retain stable-ID selection, separate active highlight, disabled-node rules, supported selection cancellation and keyboard navigation. Expanded keys and children SHALL be application data; the component SHALL own no lazy-load tickets or scheduler. Virtual row construction SHALL remain bounded by visible rows. Data/expansion reconciliation costs SHALL be documented rather than claimed to be unconditionally constant.

#### Scenario: Cancel selection while expanding
- **WHEN** a node selection handler cancels selection or replaces the node set
- **THEN** selection and expansion follow their independent cancellation and stable-identity rules
- **AND** a replacement node is not expanded through a stale event

#### Scenario: Collapse during a load
- **WHEN** an application loads children asynchronously and the branch is collapsed, replaced or disposed before completion
- **THEN** the documented application pattern rejects obsolete completion for the replaced or disposed data
- **AND** publishing valid child data does not reopen a collapsed branch or restore a removed node's selection

#### Scenario: Many open branches and selected keys
- **WHEN** performance is measured with many expanded branches or selected keys
- **THEN** the report distinguishes reconciliation work from constructed visible rows
- **AND** a single-open-parent fixture is not evidence of constant work for every tree shape

## ADDED Requirements

### Requirement: Tree selection is independent of descendants
Single selection SHALL choose one node and multiple selection SHALL choose explicit node keys independently. Choosing a parent SHALL not choose descendants, and choosing a child SHALL not choose or mark its ancestors mixed. Expanding or publishing children SHALL not change chosen keys or emit synthetic user-selection notifications.

#### Scenario: Parent and child selection
- **WHEN** a user chooses a parent and then one of its children in multiple-selection mode
- **THEN** only those explicitly chosen keys are selected and siblings remain unchanged

#### Scenario: Publish children under a selected branch
- **WHEN** an application publishes new children under a selected node
- **THEN** the parent remains selected, new children are unselected and no user-selection callback is emitted
