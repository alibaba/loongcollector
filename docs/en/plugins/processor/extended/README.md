# Go plugins

Go processors run in the order specified in the `processors` array. With a native input, you can run native processors first and then Go processors. Pipelines with Go inputs support only Go processors.

Choose from the [list of processors](../../overview.md#processing), check the order against the [combination rules](../processors.md#rules-for-combining-plugins), and inspect the resulting fields with [`flusher_stdout`](../../flusher/extended/flusher-stdout.md).
