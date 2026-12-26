# 扩展插件

Go 处理插件按 `processors` 数组的顺序执行。原生输入可以先使用原生处理插件，再接 Go 处理插件。使用 Go 输入时，处理链只能包含 Go 处理插件。

请从[处理插件列表](../../overview.md#处理)选择插件，按[组合规则](../processors.md#插件组合规则)核对顺序，再用 [`flusher_stdout`](../../flusher/extended/flusher-stdout.md) 检查处理后的字段。
