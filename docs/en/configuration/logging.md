# Logs

**LoongCollector** consists of a C++ process and Go plugins. The **C++ process logs** use spdlog, configured in `apsara_log_conf.json`. The **Go plugin logs** use seelog, configured in `plugin_logger.xml`.

`{conf}` and `{log}` denote the configuration and log roots. By default, these are `conf/` and `log/` under the installation directory. See [Directory layout](../installation/loongcollector-dir.md) to change them.

In [Logtail compatibility mode](../installation/logtail-mode.md), the Linux community build reads the logging configuration from the executable directory and writes `loongcollector.LOG` and `go_plugin.LOG` there by default. The C++ logger name prefix changes to `/apsara/sls/ilogtail`. Explicit paths in the logging configuration take precedence. The rest of this page uses the default LoongCollector layout.

---

## Main process logs (C++ and spdlog)

| Item | Description |
| --- | --- |
| Configuration file | `{conf}/apsara_log_conf.json` |
| Startup diagnostics | Before loading `apsara_log_conf.json`, the process writes initialization details to `{log}/logger_initialization.log`. |
| Main log file | **`{log}/loongcollector.LOG`** |
| Logger name prefix | **`/apsara/loongcollector`** |
| Root logger | **`/`** is the fallback logger. |

The **levels** recognized in JSON and environment variable mappings are `TRACE`, `DEBUG`, `INFO`, `WARNING`, `ERROR`, and `FATAL`.

The `LOGTAIL_LOG_LEVEL` environment variable affects both the main C++ collector logger and the Go plugin logger. C++ converts the value to uppercase and checks it against the levels above. A recognized value overrides the main collector's log level. To adjust both loggers temporarily, use `trace`, `debug`, `info`, or `error`.

**Defaults.** If `apsara_log_conf.json` is missing or invalid, the collector creates a default spdlog configuration and tries to write it back. Logger `/` uses `WARNING` and **`/apsara/loongcollector`** uses `INFO`. They share an `AsyncFileSink` that writes to **`{log}/loongcollector.LOG`**.

The following example assumes installation in `/opt/loongcollector`. Adjust the absolute paths in both the JSON and XML examples and give the runtime account write access to the target directory.

```json
{
	"Loggers": {
		"/": {
			"AsyncFileSink": "WARNING"
		},
		"/apsara/loongcollector": {
			"AsyncFileSink": "INFO"
		}
	},
	"Sinks": {
		"AsyncFileSink": {
			"Type": "AsyncFile",
			"MaxLogFileNum": 10,
			"MaxLogFileSize": 20000000,
			"MaxDaysFromModify": 300,
			"LogFilePath": "/opt/loongcollector/log/loongcollector.LOG",
			"Compress": "Gzip"
		}
	}
}
```

---

## Plugin logs (Go and seelog)

| Item | Description |
| --- | --- |
| Configuration file | **`{conf}/plugin_logger.xml`** |
| Default log file | **`{log}/go_plugin.LOG`** |
| If the XML file is missing | The collector generates `plugin_logger.xml` from a template. |

**Levels.** Seelog uses lowercase names such as `trace`, `debug`, `info`, `warn`, `error`, and `critical`. The default production configuration uses an asynchronous logger at level **`info`**.

Go converts `LOGTAIL_LOG_LEVEL` to lowercase and replaces `minlevel` in the XML. C++ uses `WARNING` and `FATAL` where Go expects `warn` and `critical`. To select these levels, unset the environment variable and configure JSON and XML separately so that both loggers recognize their settings.

The example below retains ten rotated files. When temporarily enabling `debug`, monitor log growth and check for sensitive fields. Restore the previous log level after troubleshooting.

```xml
<seelog type="asynctimer" asyncinterval="500000" minlevel="info" >
 <outputs formatid="common">
  <rollingfile type="size" filename="/opt/loongcollector/log/go_plugin.LOG" maxsize="20000000" maxrolls="10"/>
 </outputs>
 <formats>
  <format id="common" format="%Date %Time [%LEV] [%File:%Line] [%FuncShort] %Msg%n" />
 </formats>
</seelog>
```

For plugin logging interfaces and debugging, see [Logging from plugins](../developer-guide/plugin-development/plugin-debug/logger-api.md).
