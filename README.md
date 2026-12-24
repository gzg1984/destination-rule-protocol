# Destination Rule Protocol

This Go module defines the shared API between a destination-rule implementation and its calling service. It intentionally contains only protocol types; module implementations, registries, persistence, path validation, and action execution belong to their respective projects.

## Implementing a rule module

A rule module implements `destinationrules.Module`:

- `Metadata()` returns a stable adapter ID, the adapter's own rules/baseline version, and display metadata.
- `InspectDirectory(root)` performs read-only inspection and returns module-owned baseline JSON.
- `BuildPlan(input)` converts the target root and its baseline into review items and proposed actions. It must not mutate the filesystem.
- A module may additionally implement `destinationrules.PosterProvider` to select a local poster for a relative item path.

`PlanInput.Baseline` is opaque to the caller and belongs to the module. Keep its JSON shape compatible with previously stored baselines, or bump the rule version and coordinate migration in the calling service.

`PlanItem.Status` is currently expected to be one of `proposed`, `manual`, or `unsupported`. The caller may mark an action `blocked` after applying its own safety checks. `Action` values are proposals only: the caller must validate paths and require approval before executing them.

## Versioning

The Go module's semantic version controls source compatibility of this protocol. `Metadata.Version` controls the rule implementation and baseline compatibility; do not treat the two versions as interchangeable.

The initial module path is `github.com/gzg1984/destination-rule-protocol`. Publish a tagged Go module version before other projects depend on it.

The initial API release is `v0.1.0`. Status and action strings should use the
`PlanItemStatus*` and `ActionType*` constants rather than introducing caller-
specific spellings.
