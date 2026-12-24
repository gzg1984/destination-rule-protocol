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

## Supported actions

The protocol defines these action types:

- `move`: move an existing file to a new path.
- `image_crop`: create a cropped image. `ImageTransform.Crop` is required. `Mode` is `center` or `rectangle`; both use `Width` and `Height` as crop dimensions. Rectangle mode additionally uses pixel coordinates `X` and `Y` relative to the source image's top-left corner. Center mode requires both coordinates to be zero.
- `image_resize`: create an image at the exact `Width` and `Height` in `ImageTransform.Resize`; aspect ratio may change.
- `image_pad`: create a larger canvas with the source centered on it. `ImageTransform.Pad` supplies canvas `Width`, `Height`, and `Color` (`black` or `white`); the canvas cannot be smaller than the source.
- `delete_duplicate`: propose deleting one duplicate while retaining the other. `Action.DuplicateFiles` must provide both `KeepPath` and `DeletePath`; the caller must independently verify that both files are true duplicates before deletion. A rule's proposal alone is never sufficient authorization to delete.

Image actions create a separate output file. The source and destination must differ, the destination must not already exist, and callers should constrain both paths to the destination root. The initial caller implementation supports JPEG and PNG input and output; the output extension selects JPEG or PNG encoding. These operations only transform pixels as specified and do not infer framing, crop regions, or target dimensions.

Duplicate-file actions identify the exact path to preserve and the exact path to remove. The caller must validate both paths, verify their contents using its own duplicate policy, and repeat that verification immediately before deletion. If the caller supports rollback, it can restore the deleted path by copying from `KeepPath`, but only after verifying that the retained file still matches the originally verified content.

## Action ordering

The order of actions in each `PlanItem.Actions` slice is significant. A caller must preserve that order and execute the selected actions sequentially in their original relative order; it must not reorder or run them in parallel. This ordering applies within one plan item only; the protocol does not define an execution order across `Plan.Items`.

Ordering is not a dependency or transaction guarantee. It does not imply that a later action may rely on an earlier action's output or path changes, nor that later actions are skipped when an earlier action fails. Callers define failure handling and must validate the complete selected action set according to their execution model. Actions that require prerequisites need explicit dependency semantics beyond this ordering contract.

## Versioning

The Go module's semantic version controls source compatibility of this protocol. `Metadata.Version` controls the rule implementation and baseline compatibility; do not treat the two versions as interchangeable.

The initial module path is `github.com/gzg1984/destination-rule-protocol`. Publish a tagged Go module version before other projects depend on it.

The initial API release was `v0.1.0`; image transformation actions are added in
`v0.2.0`. Status and action strings should use the `PlanItemStatus*` and
`ActionType*` constants rather than introducing caller-specific spellings.
