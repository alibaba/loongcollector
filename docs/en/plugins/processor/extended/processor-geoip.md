# IP geolocation

## Overview

`processor_geoip` looks up the IP address in a specified field using a local GeoIP database in MMDB format. It adds location data such as country, subdivision, city, longitude, and latitude. [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/geoip/processor_geoip.go)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Enriches each log event using the IP address in SourceKey. Metrics and spans pass through unchanged.

## Stability

[Stable](../../stability-level.md)

## Recommended version

* Use iLogtail v1.0.27 or later.
* The plugin ships without a GeoIP database. Set `DBPath` to an MMDB file that supports City lookups.

## Configuration parameters

| Parameter | Type | Required | Description |
| ------------- | ------ | -------- | ------------------------------------------------------------------------------------------------- |
| Type | string | Yes | Set to `processor_geoip`. |
| SourceKey | string | Yes | Name of the original IP address field. Use `__source__` for the IP address of the collector host. |
| DBPath | string | Yes | Absolute path to a readable City database in MMDB format. |
| Language | string | No | Language key used for location names in the database. Defaults to `zh-CN`. |
| IPValueFlag | bool | No | The default `false` parses IPv4 or IPv6 address strings. Set to `true` to interpret a decimal integer as an IPv4 address. |
| NoProvince | bool | No | Defaults to `false`. Set to `true` to omit both the subdivision name and code. |
| NoCity | bool | No | Omit city information. Defaults to `false`, which includes it. |
| NoCountry | bool | No | Defaults to `false`. Set to `true` to omit both the country or region name and code. |
| NoCountryCode | bool | No | The current implementation ignores this option. The `NoCountry` setting controls both the country or region name and the code. |
| NoCoordinate | bool | No | Omit longitude and latitude. Defaults to `false`, which includes them. |
| NoKeyError | bool | No | Warn if SourceKey is missing. Defaults to `false`. |
| NoMatchError | bool | No | Warn if the IP address is invalid or no match is found. Defaults to `false`. |
| KeepSource | bool | No | Defaults to `true`. With `false`, the processor removes an ordinary source field before lookup. It does not restore the original if the IP address is invalid or the lookup fails. |

## Examples

The output shows only the relevant fields, with byte values displayed as text. Create the log directory first. Load one example at a time, then append the test data to the file.

This example uses MaxMind's [GeoIP2 City test database](https://github.com/maxmind/MaxMind-DB/blob/45a91564fdae1158c50be0570e85338c52a7a9e2/test-data/GeoIP2-City-Test.mmdb). Save it at `/home/geoip/GeoIP2-City-Test.mmdb` or update `DBPath` to its location. The processor reads the IP address from `content`. Use the test data only to verify the field mapping. It is unsuitable for real geolocation.

* Input

```bash
echo '81.2.69.142' >> /home/test-log/test.log
```

* Collection configuration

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
    Language: en
    KeepSource: true
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* Output

```json
{
    "content": "81.2.69.142",
    "content_city_": "London",
    "content_province_": "England",
    "content_province_code_": "ENG",
    "content_country_": "United Kingdom",
    "content_country_code_": "GB",
    "content_longitude_": "-0.09310000",
    "content_latitude_": "51.51420000"
}
```

> The added fields use SourceKey as a prefix. The actual fields depend on the GeoIP database and the configured `No*` switches.
