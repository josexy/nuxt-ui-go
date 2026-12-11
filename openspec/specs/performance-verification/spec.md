# performance-verification Specification

## Purpose
Make performance and interaction claims reproducible by defining separate workload classes, truthful frame accounting, and evidence boundaries for headless, native desktop, and browser checks.

## Requirements

### Requirement: Steady benchmarks measure settled builds

Steady-view benchmarks SHALL settle animations by advancing the test clock or disabling component motion before timing. They SHALL record builds per operation as well as time and allocation. Animation benchmarks SHALL advance time deliberately and remain separate. A Tester operation containing multiple builds SHALL not be labeled a single native frame or converted into GPU FPS.

#### Scenario: Popup benchmark initialization
- **WHEN** a benchmark opens a Select or InputMenu before measuring unchanged rendering
- **THEN** entry motion has finished and the benchmark confirms the expected settled build count
- **AND** it does not repeatedly measure twenty builds at a frozen animation timestamp

#### Scenario: Motion is the workload
- **WHEN** a benchmark measures hover or popup animation
- **THEN** elapsed simulated time, actual build count, and available paint count are reported separately
- **AND** the result is not compared to a motion-disabled baseline as if both measured identical work

### Requirement: Large-data evidence covers data and interaction costs

The benchmark matrix SHALL include small, medium, and 100,000-item datasets; option submission, settled builds, query changes, and bulk selection; empty and large selections; collapsed, flat, and many-open-branch trees; narrow and wide tables; and open and closed menus. Allocation bytes and counts SHALL accompany time measurements, with environment and revision provenance.

#### Scenario: A fast steady frame hides expensive submission
- **WHEN** an explicit-state implementation moves work out of rendering
- **THEN** submission and first-search costs are reported alongside the improved steady builds
- **AND** peak or retained-memory observations are recorded for data growth and shrink workloads

#### Scenario: Table and tree scaling
- **WHEN** reporting Table or Tree scalability
- **THEN** the report includes selected-count, expanded-branch-count, and column-count variation
- **AND** row-builder bounds are distinguished from CPU work outside the row builders

### Requirement: Acceptance uses structural gates and controlled comparisons

Each phase SHALL pass its observable regression scenarios and the structural scaling gates specified in the design. Before/after timing comparisons SHALL use the same workload, machine, toolchain, and motion settings with repeated samples. Numerical targets SHALL be labeled measured results or engineering acceptance budgets, never guaranteed cross-platform frame rates.

#### Scenario: No per-item steady allocation
- **WHEN** an unchanged submitted-choice viewport grows from 100 to 100,000 source items
- **THEN** identity validation, source scanning, and per-source-item steady allocations remain absent
- **AND** any material timing regression is investigated before the phase is accepted

#### Scenario: A test environment lacks a required capability
- **WHEN** a required desktop, browser, race, or platform check cannot run
- **THEN** the evidence identifies the missing environment and the affected claim
- **AND** that check is neither marked passed nor silently replaced by a weaker first-frame check

### Requirement: Paint-only claims require the appropriate event path

Public Tester pointer helpers SHALL NOT alone prove zero builds during initial host pointer delivery. Zero-build hover remains deferred; future claims SHALL use a native event path or an instrumented upstream harness. Input builds and animation builds SHALL be measured separately. Restored color transitions may rebuild while running; zero tick-build claims apply only to supported native poses. Earlier immediate-color measurements SHALL NOT be evidence for the restored implementation.

#### Scenario: A public Tester move settles
- **WHEN** a test moves the pointer, checks the final color, and observes no pending later frames
- **THEN** it reports the observed transition and no continued work after the transition settles
- **AND** it does not infer the initial host-event build count from that result

### Requirement: Implementation verification follows current repository rules

Affected code SHALL pass relevant regressions, Go lint, verification, website checks/builds, and generated-reference checks. UI changes SHALL include affected browser interactions and native rendering/interaction checks. API and appearance migrations SHALL update bilingual sources and generated artifacts within the same phase. Historical audit-specific exceptions SHALL not silently exempt later implementation work.

#### Scenario: A public choice signature changes
- **WHEN** a phase replaces an option-slice API with explicit state
- **THEN** library tests, Gallery, standalone examples, website previews, copyable programs, and generated references agree on the new API before that phase is accepted

#### Scenario: A new worker publishes results
- **WHEN** background filtering is introduced
- **THEN** cancellation, stale-result, unmount, and window-close regressions pass
- **AND** race checks run on a supported environment or remain explicitly unverified with the environmental reason
