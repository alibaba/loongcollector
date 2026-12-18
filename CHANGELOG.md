# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/), but make some changes.

## Release tags

- `public` for changes that will be published in release notes.
- `inner` for other changes.

## Platform tags

This project will generate binaries for at least two platforms (Linux/Windows.noarch), so please add platform tag for
your changes, such as:

- `both` for all platforms.
- `win` for Windows.
- `linux` for Linux on amd64 or arm64 arch.
- `linux.arm` for Linux on arm64 arch.
- ....

## Type of changes

- `added` for new features.
- `updated` for changes in existing functionality.
- `deprecated` for soon-to-be removed features.
- `removed` for now removed features.
- `fixed` for any bug fixes.
- `security` in case of vulnerabilities.
- `doc` for doc changes.
- `test` for tests.

## Example

- [public] [both] [updated] add a new feature


## [3.4.1] - 2026-09-20

See [changes/v3.4.1.md](changes/v3.4.1.md) for details.

## [Unreleased]
- [public] [both] [updated] Improve Go pipeline throughput and unify plugin event interfaces
- [public] [both] [updated] Upgrade the Go toolchain to 1.26.12
- [public] [both] [updated] Expand the initial read window for recently created files
- [public] [both] [fixed] Handle pipeline load failures safely during rollback
