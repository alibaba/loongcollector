# Extensions

Extensions provide authentication, encoding, decoding, filtering and circuit breaking for Go plugins. Omit `extensions` in all-native pipelines. Choose one of these configuration methods based on the options supported by the calling plugin.

* **Inline configuration**. Set `Type` on the calling plugin and put parameters in a sibling `Options` object. For example, when `FlushInterceptor.Type` is `ext_groupinfo_filter`, specify the filter conditions in `FlushInterceptor.Options`.
* **Named reference**. In the top-level `extensions` array, declare `Type: <type>/<name>` and put parameters alongside `Type`. Reference the same full name in the calling plugin. An unknown name causes an error. If the instance exists, the plugin uses it as configured and ignores `Options` on the reference.

A top-level declaration alone does not change delivery. Use the full name to reference an extension. With the type alone, a plugin may create another instance without the intended parameters. For example, a [group filter](ext-groupinfo-filter.md) with no conditions passes every event group.

* [Basic Auth](ext-basicauth.md) authenticates requests for plugins that support it.
* The [decoder](ext-default-decoder.md) and [encoder](ext-default-encoder.md) convert protocol data.
* The [group filter](ext-groupinfo-filter.md) selects data by event group information.
* The [circuit breaker](ext-request-breaker.md) limits subsequent requests after repeated failures.

Before configuring extensions, check the [plugin overview](../overview.md) and confirm which extension types the input or flusher supports.
