# rsync file transfer logs

[Chinese version](rsync-log-file.md)

## Contributor

[`idawnlight`](https://github.com/idawnlight)

## Description

With `--log-file`, rsync prefixes messages with the time and process ID. The following command uses `%i` for the change type, `%n` for the filename, and `%L` for the link target. The example interprets local time as UTC+8.

Use the following Bash commands to generate test logs in a temporary directory. You need a version of rsync that supports `--log-file-format`. The commands print the log path. To test the generated logs, set the input path to that absolute path. You can also use the fixed sample below.

```bash
(
  set -eu
  work=$(mktemp -d)
  cd "$work"
  mkdir in out
  printf '%s\n' 'log sample' >'in/hello world.txt'
  ln -s 'hello world.txt' in/latest
  rsync -a --itemize-changes --log-file="$PWD/rsync.log" \
    --log-file-format='%i %n%L' in/ out/
  printf '%s\n' "$PWD/rsync.log"
)
```

## Sample input

Use an isolated [test installation](../../docs/en/installation/quick-start.md). Create `samples/` in the installation directory and load the YAML below. Once the configuration takes effect, append the following UTF-8 text to `./samples/rsync.log`. End the last line with a newline.

```text
2023/07/11 23:01:36 [89634] building file list
2023/07/11 23:01:36 [89634] >f+++++++++ hello world.txt
2023/07/11 23:01:36 [89634] cL+++++++++ latest -> hello world.txt
2023/07/11 23:01:36 [89634] .d..t.... output/
2023/07/11 23:01:36 [89634] *deleting old file.txt
2023/07/11 23:01:36 [89634] hf+++++++++ saved => hello world.txt
```

## Sample output

The JSON below shows only the application fields from [standard output](../../docs/en/plugins/flusher/extended/flusher-stdout.md). The last three entries are additional fixtures for testing short change codes, deletion records, and hard links. The commands above copy only files and symbolic links in the temporary directory.

```json
[
  {
    "log_time": "2023/07/11 23:01:36",
    "pid": "89634",
    "message": "building file list",
    "utc_time": "2023-07-11T15:01:36Z"
  },
  {
    "pid": "89634",
    "itemize": ">f+++++++++",
    "path": "hello world.txt"
  },
  {
    "pid": "89634",
    "itemize": "cL+++++++++",
    "path": "latest",
    "link_target": "hello world.txt"
  },
  {
    "itemize": ".d..t....",
    "path": "output/"
  },
  {
    "itemize": "*deleting",
    "path": "old file.txt"
  },
  {
    "itemize": "hf+++++++++",
    "path": "saved",
    "link_target": "hello world.txt"
  }
]
```

## Collection configuration

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - ./samples/rsync.log
processors:
  - Type: processor_regex
    SourceKey: content
    Regex: '^(\d{4}/\d{2}/\d{2} \d{2}:\d{2}:\d{2}) \[(\d+)\] (.*)$'
    Keys: [log_time, pid, message]
  - Type: processor_regex
    SourceKey: message
    Regex: '^([<>ch.][fdLDS]\S{7}(?:\S{2})?|\*deleting) +(.+?)(?: (?:->|=>) (.+))?$'
    Keys: [itemize, path, link_target]
    KeepSource: true
    NoMatchError: false
  - Type: processor_gotime
    SourceKey: log_time
    SourceFormat: "2006/01/02 15:04:05"
    SourceLocation: 8
    DestKey: utc_time
    DestFormat: "2006-01-02T15:04:05Z07:00"
    DestLocation: 0
    SetTime: true
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

The rule handles both 9-character and 11-character change codes in the sample and recognizes `*deleting`. If filenames can contain `->` or `=>` surrounded by spaces, adapt the parser to your naming conventions. Adjust `SourceLocation` for other time zones.
