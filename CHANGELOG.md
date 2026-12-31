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

## [Unreleased]
- [public] [both] [added] Add flusher_iotdb plugin to write metric events to Apache IoTDB
- [public] [both] [updated] Reuse the simdjson parser per thread in processor_parse_json_native
- [public] [both] [security] Upgrade the source build requirement to Go 1.25.9+ and update vulnerable Go dependencies
- [public] [linux] [removed] Remove CRI v1alpha2 compatibility and require CRI v1 (containerd 1.6+)
- [inner] [both] [updated] Support SLS Metricstore output
