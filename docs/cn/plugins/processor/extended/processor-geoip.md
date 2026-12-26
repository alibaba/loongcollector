# IP 地理位置

## 简介

`processor_geoip` 插件可以根据指定字段中的 IP 地址，从本地 GeoIP 数据库（mmdb 格式）中查询并补充国家、省份、城市、经纬度等地理位置信息。[源代码](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/geoip/processor_geoip.go)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 根据 Log 事件中 SourceKey 的 IP 值补充地理位置信息，Metric/Span 事件原样透传。

## 版本

[Stable](../../stability-level.md)

## 版本说明

* 推荐版本：iLogtail v1.0.27 及以上
* 插件本身不包含 GeoIP 数据库，需通过 `DBPath` 指定与 City 查询兼容的 MMDB 文件。

## 配置参数

| 参数 | 类型 | 是否必选 | 说明 |
| ------------- | ------ | -------- | ------------------------------------------------------------------------------------------------- |
| Type | string | 是 | 插件类型，固定为 `processor_geoip`。 |
| SourceKey | string | 是 | 存放 IP 地址的原始字段名。取值为 `__source__` 时使用采集端本机 IP。 |
| DBPath | string | 是 | 可读的 City 数据库文件绝对路径，格式为 MMDB。 |
| Language | string | 否 | 地理位置名称的语言（对应数据库中的语言键）。默认 `zh-CN`。 |
| IPValueFlag | bool | 否 | 默认 `false`，解析 IPv4 或 IPv6 地址字符串。设为 `true` 时，将十进制整数按 IPv4 解析。 |
| NoProvince | bool | 否 | 默认 `false`。设为 `true` 时同时省略省级行政区名称和代码。 |
| NoCity | bool | 否 | 是否不补充城市信息。默认 `false`（补充）。 |
| NoCountry | bool | 否 | 默认 `false`。设为 `true` 时同时省略国家或地区名称和代码。 |
| NoCountryCode | bool | 否 | 当前实现未单独读取此项。国家或地区名称和代码由 `NoCountry` 一起控制。 |
| NoCoordinate | bool | 否 | 是否不补充经纬度信息。默认 `false`（补充）。 |
| NoKeyError | bool | 否 | 找不到 SourceKey 时是否告警。默认 `false`。 |
| NoMatchError | bool | 否 | IP 无效或无法匹配时是否告警。默认 `false`。 |
| KeepSource | bool | 否 | 默认 `true`。设为 `false` 时，普通源字段在查询前即被删除，IP 无效或查询失败也不会恢复原文。 |

## 样例

以下输出仅列出相关字段，字节内容按文本展示。请先创建日志目录，单独加载每个示例，再向文件追加测试数据。

本例使用 MaxMind 的 [GeoIP2 City 测试数据库](https://github.com/maxmind/MaxMind-DB/blob/45a91564fdae1158c50be0570e85338c52a7a9e2/test-data/GeoIP2-City-Test.mmdb)。将它放在 `/home/geoip/GeoIP2-City-Test.mmdb` 或按实际位置修改 `DBPath`。处理插件读取 `content` 字段中的 IP 地址。示例结果只用于验证字段映射，测试数据库不适合实际定位。

* 输入

```bash
echo '81.2.69.142' >> /home/test-log/test.log
```

* 采集配置

```yaml
enable: true
inputs:
  - Type: input_file
    FilePaths:
      - /home/test-log/test.log
processors:
  - Type: processor_geoip
    SourceKey: content
    DBPath: /home/geoip/GeoIP2-City-Test.mmdb
    Language: zh-CN
    KeepSource: true
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

```json
{
    "content": "81.2.69.142",
    "content_city_": "伦敦",
    "content_province_": "英格兰",
    "content_province_code_": "ENG",
    "content_country_": "英国",
    "content_country_code_": "GB",
    "content_longitude_": "-0.09310000",
    "content_latitude_": "51.51420000"
}
```

> 说明：补充字段名以 SourceKey 为前缀，实际返回的字段取决于所用 GeoIP 数据库的数据与配置的 `No*` 开关。
