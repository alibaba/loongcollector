# Git commit logs

[Chinese version](Git-commit-log.md)

## Contributor

[LH0310](https://github.com/LH0310)

## Description

Each Git repository has a commit history that you can view with `git log`. A new commit updates that history, but Git does not automatically write a text log for a collector to read.

The following `post-commit` hook appends new commits in the current repository to a dedicated file for collection. It skips existing commits and does not propagate to other clones.

Check `core.hooksPath` in a test repository first. If you use the default hooks directory, run `git rev-parse --git-path hooks/post-commit` to find the hook. Integrate the following logic into any existing hook and make the file executable. For a real deployment, set `log_file` in the hook and `FilePaths` in the YAML to the same absolute path and create the parent directory in advance. With `umask 077`, only the creator can read and write new files. If the hook and the collector run under different accounts, grant the collector account permission to traverse the directory and read the file. Restrict access to the log because author names and commit subjects can contain sensitive information.

```sh
#!/bin/sh
(
  set -eu
  umask 077
  log_file=/opt/loongcollector/samples/gitlog.txt
  git -c log.showSignature=false log -1 --no-color --no-decorate \
    --format='commit %H%nAuthor: %an%nDate: %aI%n%n    %s' >>"$log_file"
)
```

The format uses `%H` for the full commit ID, `%an` for the author name, `%aI` for the author date with its time zone, and `%s` for the subject line alone. You can try the sample below without installing the hook.

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/gitlog.txt`. End the last line with a newline. Allow time for the collector to flush the last multiline event.

```text
commit 73669da2a51694cac0563fd1c93a79394bfc2e60
Author: Lee
Date: 2023-07-06T19:14:56+08:00

    Document the log format
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md).

```json
{
  "hash": "73669da2a51694cac0563fd1c93a79394bfc2e60",
  "author": "Lee",
  "date": "2023-07-06T19:14:56+08:00",
  "message": "Document the log format"
}
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/gitlog.txt
    Multiline:
      StartPattern: '^commit (?:[0-9a-f]{40}|[0-9a-f]{64})$'
    FlushTimeoutSecs: 5
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^commit ([0-9a-f]{40}|[0-9a-f]{64})\nAuthor: ([^\n]+)\nDate: ([^\n]+)\n\n    (.*)$'
    Keys: [hash, author, date, message]
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```
