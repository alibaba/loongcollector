# Write an extension

Extensions provide reusable functions such as HTTP client authentication and data encoding to other plugins in the same Go pipeline.

## Extension interface

```go
type Extension interface {
    Description() string
    Init(Context) error
    Stop() error
}
```

Implement both the [Extension](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/extension.go) interface and the interface required by the caller. For example, [ext_basicauth](https://github.com/alibaba/loongcollector/blob/main/plugins/extension/basicauth/basicauth.go) implements [ClientAuthenticator](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/extensions/authenticator.go).

The caller uses `ctx.GetExtension(name, cfg)` to obtain `(pipeline.Extension, error)`. Handle the error before checking the required interface with a two-result type assertion. The [lookup code](https://github.com/alibaba/loongcollector/blob/main/pluginmanager/context_imp.go) follows these rules.

* Return an existing registered instance if one is found.
* A name containing `/`, such as `ext_basicauth/user1`, must match an instance declared under `extensions`. A missing instance returns an error.
* For a type name without `/` and no matching instance, the plugin manager can create an instance from the supplied `cfg`. For example, `flusher_http` accepts inline authentication settings under `Authenticator.Options`.

## Develop an extension

1. Validate settings and initialize resources in `Init`. Release resources in `Stop`. Synchronize access to state shared by multiple callers.
2. In `init`, call [pipeline.AddExtensionCreator](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/plugin.go) or register a constructor in `pipeline.Extensions` that returns a fresh instance. Prefix the plugin name with `ext_` and set `Type` to the registered name.
3. Use the [Basic authentication example](../../../plugins/extension/ext-basicauth.md) to test inline configuration, named instances, unknown names, and incompatible interfaces. Keep credentials out of logs.
4. Add the package to the [plugin manifest](how-to-custom-builtin-plugins.md), run `make import_plugins`, and check the generated imports. Run the [unit tests](../../test/unit-test.md), [end-to-end tests](../../test/e2e-test.md), and `make lint`. In the pull request, describe when to use the plugin, how to configure it, and what you verified.
