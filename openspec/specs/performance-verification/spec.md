# performance-verification Specification

## Purpose
Make performance and interaction claims reproducible by defining separate workload classes, truthful frame accounting, and evidence boundaries for headless, native desktop, and browser checks.

## Requirements

### Requirement: Steady benchmarks measure settled builds
Steady retained-view benchmarks SHALL settle animations and report element construction, bindings, available paint counts, time and allocations for the measured operation. Animation workloads SHALL advance time separately. Tester operations SHALL not be mislabeled native frames or converted into GPU FPS. Legacy per-frame build counts SHALL not be required when the engine no longer exposes that model.

#### Scenario: Popup benchmark initialization
- **WHEN** a benchmark opens a Select or InputMenu before measuring settled updates
- **THEN** entry motion has settled and the recorded work describes the retained engine's actual operations
- **AND** frozen-clock transition work is not presented as a steady interaction cost

#### Scenario: Motion is the workload
- **WHEN** a benchmark measures hover or popup motion
- **THEN** simulated time, construction, binding and available paint counts are distinguished
- **AND** it is not compared to a motion-disabled workload as if they were identical

### Requirement: Large-data evidence covers data and interaction costs
Supported scalability claims SHALL include representative small and large datasets and distinguish publication, search, selection snapshots and settled rendering. Table/Tree claims SHALL account for relevant columns, chosen keys and expanded branches. Evidence SHALL identify environment, revision, timings and allocations. Removed features SHALL not require stress modes or a legacy benchmark matrix merely to complete migration.

#### Scenario: A fast steady frame hides expensive submission
- **WHEN** publishing a collection moves work out of subsequent rendering
- **THEN** reports distinguish publication and first-search costs from settled work
- **AND** a claim about growth or shrink memory includes the relevant retained or peak-memory evidence

#### Scenario: Table and tree scaling
- **WHEN** documentation claims Table or Tree scalability
- **THEN** evidence varies relevant selected counts, expanded branches or column counts
- **AND** visible-row construction is distinguished from reconciliation outside row builders

### Requirement: Acceptance uses structural gates and controlled comparisons
Each phase SHALL pass the current supported regression contract and its structural work bounds. Before/after timing claims SHALL use comparable workloads and environments with repeated samples. Historical tests SHALL receive explicit retained, replaced, removed-feature or native-limitation dispositions. Numerical observations SHALL not become cross-platform frame-rate guarantees, and unsupported behavior SHALL not be marked passing.

#### Scenario: No per-item steady allocation
- **WHEN** an unchanged choice viewport's source grows from 100 to 100,000 items
- **THEN** unrelated later updates do not repeatedly validate identities, scan sources or allocate once per source item
- **AND** a material regression in the supported path is investigated

#### Scenario: A test environment lacks a required capability
- **WHEN** a required desktop, browser, race or platform check cannot run
- **THEN** the record identifies the missing environment and the affected claim
- **AND** the check is not marked passed or replaced silently by compilation or a first-frame check

#### Scenario: Retire a drag continuation test
- **WHEN** a historical Carousel test checks a removed drag-release trajectory
- **THEN** its disposition cites the approved gesture removal and migration documentation
- **AND** button/key page navigation and effective-change callbacks still have passing tests

#### Scenario: A native limitation is reproduced
- **WHEN** a historical Table test expects root-owned-popup selection emphasis
- **THEN** the record maps it to the documented native limitation and a reproducer
- **AND** selection identity, readable text, focus restoration and callback regressions still have passing tests

### Requirement: Paint-only claims require the appropriate event path
Paint-only and no-work claims SHALL name the measured event path and available native instrumentation. A settled Tester operation alone SHALL not prove zero work during host input delivery. Construction, binding and paint work SHALL be distinguished, and evidence from the previous engine or a different motion configuration SHALL not prove a current runtime claim.

#### Scenario: A public Tester move settles
- **WHEN** a test moves the pointer, observes the final color and finds no later pending frames
- **THEN** it reports that observable transition and settled work
- **AND** it does not infer unmeasured host-event work or GPU performance

### Requirement: Implementation verification follows current repository rules
Affected code SHALL pass relevant regressions, Go lint/verification, website checks/builds and generated-reference checks. UI changes SHALL include affected browser and available native interactions, with unavailable checks recorded. Public API and appearance changes SHALL update bilingual sources and generated examples in the same phase. Scope reduction SHALL not itself count as implementation completion.

#### Scenario: A public choice signature changes
- **WHEN** a phase replaces a legacy submission API with reactive items and selection
- **THEN** library tests, affected examples, previews, copied programs and generated references agree on the supported API

#### Scenario: A new worker publishes results
- **WHEN** background work is introduced or retained during migration
- **THEN** relevant cancellation, stale-result, unmount and window-close regressions pass
- **AND** supported race checks run or are explicitly unverified with an environmental reason
