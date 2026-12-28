# Changelog

Pre-1.0: a minor version may change behaviour. Changes that stop a program from
compiling are in `docs/MIGRATING.md`.

## Unreleased

### Changed

- `widget.Icon` decodes its PNG when the image is set, not at its first draw.
  `NewIcon` now calls its image provider once, at construction, and decodes what
  it returns; `SetImage` and `SetImageProvider` decode at once too (the provider
  is called there). They allocate, because the PNG decoder keeps state, so call
  them at setup: `SetImage` used to keep the string and not allocate. Drawing an
  icon that was set up allocates nothing, from the first draw on. A provider that
  later returns another image is still decoded by `Draw`, which then allocates.
  An app whose provider has side effects, or answers only after setup, sees the
  call move from the first draw to `NewIcon`.
