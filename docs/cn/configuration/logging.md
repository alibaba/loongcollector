# 日志

**LoongCollector** 由 C++ 主进程与 Go 扩展插件等组成，运行日志分为 **C++ 主进程日志**（spdlog，配置为 `apsara_log_conf.json`）与 **插件 / Go 侧日志**（seelog，配置为 `plugin_logger.xml`）。

下文的 `{conf}` 和 `{log}` 分别表示配置根目录和日志根目录，在默认布局中为安装目录下的 `conf/` 和 `log/`。自定义目录见[目录结构说明](../installation/loongcollector-dir.md)。

Linux 社区版启用 [Logtail 兼容模式](../installation/logtail-mode.md)后，默认在可执行文件所在目录读取日志配置并写入 `loongcollector.LOG` 和 `go_plugin.LOG`，C++ Logger 的名称前缀改为 `/apsara/sls/ilogtail`。如果已经配置了输出路径，请以日志配置文件为准。下文采用默认的 LoongCollector 目录布局。

---

## 主进程日志（C++ / spdlog）

| 项 | 说明 |
| --- | --- |
| 配置文件 | `{conf}/apsara_log_conf.json` |
| 启动诊断 | 在加载 `apsara_log_conf.json` **之前**，会向 `{log}/logger_initialization.log` 写入初始化信息。 |
| 主日志文件 | **`{log}/loongcollector.LOG`** |
| Logger 名前缀 | **`/apsara/loongcollector`** |
| 根 Logger | **`/`**，默认用作兜底 Logger。 |

**级别**（写入 JSON 配置及环境变量映射）：`TRACE`、`DEBUG`、`INFO`、`WARNING`、`ERROR`、`FATAL`。

环境变量 `LOGTAIL_LOG_LEVEL` 同时作用于 C++ 主采集 Logger 和 Go 插件 Logger。C++ 端转换为大写后按上表解析，成功时覆盖主采集 Logger 的级别。临时调整两端时请选择通用值 `trace`、`debug`、`info` 或 `error`。

**默认行为**：若 `apsara_log_conf.json` 缺失或解析失败，会生成 spdlog **默认配置**并尽量写回该文件：`/` 使用 `WARNING`，**`/apsara/loongcollector`** 使用 `INFO`，共用 `AsyncFileSink`，落盘路径为 **`{log}/loongcollector.LOG`**。

下面以安装在 `/opt/loongcollector` 为例。复制示例时请同时调整 JSON 和 XML 中的绝对路径，确认运行用户对目标目录有写入权限。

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

## 插件日志（Go / seelog）

| 项 | 说明 |
| --- | --- |
| 配置文件 | **`{conf}/plugin_logger.xml`** |
| 默认日志文件 | **`{log}/go_plugin.LOG`** |
| 若 XML 不存在 | 会按模板 **自动生成** `plugin_logger.xml`。 |

**级别**：seelog 使用小写等级名（如 **`trace`、`debug`、`info`、`warn`、`error`、`critical`**）。默认生产选项为异步 Logger + **`info`** 级别。

Go 端把 `LOGTAIL_LOG_LEVEL` 转为小写并替换 XML 中的 `minlevel`。C++ 的 `WARNING`、`FATAL` 和 Go 的 `warn`、`critical` 拼写不同。需要这些级别时，请取消该环境变量，分别在 JSON 和 XML 中设置，避免一端无法识别。

下面的示例保留十个轮转文件。临时启用 `debug` 时，请留意日志增长和敏感字段，排查结束后恢复原日志级别。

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

插件内的日志接口和调试方法见[打印日志](../developer-guide/plugin-development/plugin-debug/logger-api.md)。
