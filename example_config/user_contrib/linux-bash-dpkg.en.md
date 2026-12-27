# dpkg logs on Debian and Ubuntu

[Chinese version](linux-bash-dpkg.md)

## Contributor

[Lr-Young](https://github.com/Lr-Young)

## Description

`dpkg` is one of the main **package management tools** on Debian and Debian-based systems. It installs, builds, removes, and manages `deb` packages. The `dpkg.log` file records those operations.

Entries in `/var/log/dpkg.log` follow several formats. This example processes action and status lines that include a package name and version. The state after `status` can contain hyphens. If both old and new versions are present, the second version goes in `extra`.

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/dpkg.log`. End the last line with a newline.

```text
2023-07-08 10:44:34 upgrade git:amd64 1:2.25.1-1ubuntu3.10 1:2.25.1-1ubuntu3.11
2023-07-08 10:44:35 status half-configured git:amd64 1:2.25.1-1ubuntu3.11
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md). Each object represents a separate event.

```json
[
  {
    "date": "2023-07-08",
    "time": "10:44:34",
    "action": "upgrade",
    "package": "git:amd64",
    "version": "1:2.25.1-1ubuntu3.10",
    "extra": "1:2.25.1-1ubuntu3.11"
  },
  {
    "date": "2023-07-08",
    "time": "10:44:35",
    "action": "status half-configured",
    "package": "git:amd64",
    "version": "1:2.25.1-1ubuntu3.11"
  }
]
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/dpkg.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d{4}-\d{2}-\d{2}) (\d{2}:\d{2}:\d{2}) (status [\w-]+|install|upgrade|configure|remove|purge|trigproc) (\S+) (\S+)(?: (.+))?$'
    Keys: [date, time, action, package, version, extra]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
