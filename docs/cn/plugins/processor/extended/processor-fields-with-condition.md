# 条件字段处理

## 简介

`processor_fields_with_condition` 插件支持根据日志部分字段的取值，动态进行字段扩展或删除。[源代码](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/fieldswithcondition/processor_fields_with_condition.go)

## 事件能力

列含义见 [概览 · 事件能力列说明](../../overview.md#事件能力列说明)。

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | 透传 | 透传 |

> 对每条 Log 事件按条件扩展/删除字段，Metric/Span 事件原样透传；当未命中条件且 DropIfNotMatchCondition=true 时该 Log 被丢弃。

## 版本

[Stable](../../stability-level.md)

### 条件判断

* 支持多字段取值比较。
* 关系运算符：equals（默认）、regexp、contains、startwith。
* 逻辑运算符支持 `and`（默认）和 `or`。

### 过滤能力

* 默认仅做字段动态处理。
* 可以开启过滤功能，未命中任意条件则丢弃。

### 处理能力

* 支持添加字段和删除字段，分别对应 `processor_add_fields` 和 `processor_drop`。
* 按顺序检查各个 `Case`，执行第一个命中分支的全部动作后停止匹配。

## 版本说明

* 推荐版本：iLogtail v1.0.33 及以上

## 配置参数

### `processor_fields_with_condition`配置

| 参数 | 类型，默认值 | 说明 |
| - | - | - |
| Type | string，无默认值（必填） | 插件类型，固定为 `processor_fields_with_condition` |
| DropIfNotMatchCondition | bool，`false` | 没有分支匹配时，默认保留日志。设为 `true` 时丢弃该日志。 |
| Switch | Array，其中 value 为 Condition，无默认值（必填） | 依次判断的条件和动作，命中第一条后停止匹配。 |

### `Condition`类型说明

| 参数 | 类型，默认值 | 说明 |
| - | - | - |
| Case | ConditionCase，无默认值（必填） | 日志数据满足的条件。|
| Actions | Array，其中 value 为 ConditionAction，无默认值（必填） | 满足条件时执行的动作。 |

### `ConditionCase`类型说明

| 参数 | 类型，默认值 | 说明 |
| - | - | - |
| LogicalOperator | string，`and` | 多个条件字段之间的逻辑运算符，取 `and` 或 `or`。 |
| RelationOperator | string，`equals` | 条件字段的关系运算符（equals/regexp/contains/startwith）。 |
| FieldConditions | map[string]string，必填 | 键为字段名，值为匹配表达式。请至少指定一个条件。默认 `and` 下，空映射 `{}` 会匹配全部日志，后续分支不会执行。 |

### `ConditionAction` 类型说明

| 参数 | 类型，默认值 | 说明 |
| - | - | - |
| type | string，必填 | 动作类型，使用小写键 `type`，值为 `processor_add_fields` 或 `processor_drop`。 |
| IgnoreIfExist | bool，`false` | 仅用于 `processor_add_fields`。默认覆盖同名字段，设为 `true` 时保留已有值。 |
| Fields | map[string]string，条件必填 | 添加字段时填写。名称和值必须是字符串，例如 `status: "200"`、`active: "true"`。 |
| DropKeys | []string，条件必填 | 删除字段时填写。每项必须是字符串，例如 `["status", "200"]`。 |

`Fields` 和 `DropKeys` 中看起来像数字或布尔值的字符串必须加引号，否则插件可能在初始化或执行动作时出现类型错误，中断处理。`IgnoreIfExist` 等布尔选项本身无需加引号。

未知的逻辑运算符和关系运算符会触发告警，并分别回退到 `and` 和 `equals`。选择 `regexp` 时，如果表达式无法编译，插件会初始化失败。

## 样例

* 采集配置（使用 `service_mock` 模拟输入）

```yaml
enable: true
inputs:
  - Type: service_mock
    LogsPerSecond: 1
    MaxLogCount: 1
    Fields:
      content : "{\"t1\": \"2022-07-22 12:50:08.571218122\", \"t2\": \"2022-07-22 12:50:08\", \"a\":\"b\",\"c\":2,\"d\":10, \"seq\": 20}"
      t1 : "2022-07-22 12:50:08.571218122"
      t2 : "2022-07-22 12:50:08"
      a : b
      c : "2"
      d : "10"
      seq : "20"
processors:
    - Type: processor_fields_with_condition
      DropIfNotMatchCondition: true
      Switch:
        - Case:
            FieldConditions:
              seq: "10"
              d: "10"
          Actions:
            - type: processor_add_fields
              IgnoreIfExist: false
              Fields:
                eventCode: event_00001
                errorName: error_oom
            - type: processor_drop
              DropKeys:
                - c
        - Case:
            FieldConditions:
              seq: "20"
              d: "10"
          Actions:
            - type: processor_add_fields
              IgnoreIfExist: false
              Fields:
                eventCode: event_00002
                errorName: error_oom2
flushers:
  - Type: flusher_stdout
    OnlyStdout: true
```

* 输出

示例命中第二条规则。以下仅列出日志正文中的字段。

```json
{
  "Index":"1",
  "a":"b",
  "c":"2",
  "content":"{\"t1\": \"2022-07-22 12:50:08.571218122\", \"t2\": \"2022-07-22 12:50:08\", \"a\":\"b\",\"c\":2,\"d\":10, \"seq\": 20}",
  "d":"10",
  "seq":"20",
  "t1":"2022-07-22 12:50:08.571218122",
  "t2":"2022-07-22 12:50:08",
  "eventCode":"event_00002",
  "errorName":"error_oom2"
}
```
