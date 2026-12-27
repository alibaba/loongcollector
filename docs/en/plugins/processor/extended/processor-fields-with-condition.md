# Process fields conditionally

## Overview

`processor_fields_with_condition` adds or removes fields according to the values of other log fields. [Source code](https://github.com/alibaba/loongcollector/blob/main/plugins/processor/fieldswithcondition/processor_fields_with_condition.go)

## Event support

See [Event support](../../overview.md#event-support) for a description of the columns.

| Log | Metric | Span |
| --- | --- | --- |
| ✓ | Pass through | Pass through |

> Conditionally adds or removes fields on each log event. Metrics and spans pass through unchanged. If no condition matches and DropIfNotMatchCondition=true, the log is dropped.

## Stability

[Stable](../../stability-level.md)

### Condition evaluation

* Compare the values of multiple fields.
* Supported comparison operators are equals (default), regexp, contains, and startwith.
* Supported logical operators are `and` (default) and `or`.

### Filtering

* By default, the processor changes fields without dropping logs.
* Enable filtering to drop logs that match no condition.

### Actions

* Add and remove fields with `processor_add_fields` and `processor_drop` respectively.
* The processor checks each `Case` in order and executes all actions in the first matching branch. It then stops matching.

## Recommended version

* Use iLogtail v1.0.33 or later.

## Configuration parameters

### `processor_fields_with_condition` settings

| Parameter | Type and default | Description |
| - | - | - |
| Type | string, required, no default | Set to `processor_fields_with_condition`. |
| DropIfNotMatchCondition | bool, `false` | Keep the log by default if no branch matches. Set to `true` to drop it. |
| Switch | Array of Condition objects, required, no default | Conditions and actions to evaluate in order. Matching stops at the first match. |

### `Condition` fields

| Parameter | Type and default | Description |
| - | - | - |
| Case | ConditionCase, required, no default | Condition that the log must satisfy.|
| Actions | Array of ConditionAction objects, required, no default | Actions to run if the condition matches. |

### `ConditionCase` fields

| Parameter | Type and default | Description |
| - | - | - |
| LogicalOperator | string, `and` | Logical operator for combining field conditions. Choose `and` or `or`. |
| RelationOperator | string, `equals` | Comparison operator for the fields (equals, regexp, contains, or startwith). |
| FieldConditions | map[string]string, required | Map of field names to match expressions. Specify at least one condition. With the default `and`, an empty map `{}` matches every log and prevents later branches from running. |

### `ConditionAction` fields

| Parameter | Type and default | Description |
| - | - | - |
| type | string, required | Action type. Use the lowercase key `type` and specify either `processor_add_fields` or `processor_drop`. |
| IgnoreIfExist | bool, `false` | Applies only to `processor_add_fields`. The default overwrites existing fields. Set to `true` to keep existing values. |
| Fields | map[string]string, conditionally required | Required for adding fields. Names and values must be strings, for example `status: "200"` or `active: "true"`. |
| DropKeys | []string, conditionally required | Required for removing fields. Each entry must be a string, for example `["status", "200"]`. |

Quote strings that look like numbers or booleans in `Fields` and `DropKeys`. Otherwise, type errors at initialization or during action execution may interrupt processing. Leave actual boolean settings such as `IgnoreIfExist` unquoted.

Unknown logical and comparison operators trigger warnings and fall back to `and` and `equals` respectively. With `regexp`, an invalid expression causes initialization to fail.

## Examples

* Collection configuration with `service_mock` as the test input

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

* Output

The example matches the second rule. Only fields from the log body are shown.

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
