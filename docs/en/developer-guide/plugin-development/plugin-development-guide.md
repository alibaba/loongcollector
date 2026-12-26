# Contribute a plugin

## Understand LoongCollector plugins

See the [plugin system](../../principle/plugin-system.md) for the architecture, design, and execution model.

## Develop native plugins in C++

1. Use the [contribution guide](../../contributing/CONTRIBUTING.md) to describe your use case, event types, configuration, and platform requirements. Discuss a new plugin's design with the community first.
2. Implement the interface and register the plugin. See [Native inputs](native-plugins/how-to-write-native-input-plugins.md), [Native flushers](native-plugins/how-to-write-native-flusher-plugins.md), and [Plugin configuration guidelines](extended-plugins/principles-of-plugin-configuration.md).
3. After [building](../../installation/sources/build.md), run the [unit tests](../test/unit-test.md) and [end-to-end tests](../test/e2e-test.md). Verify startup, updates, shutdown, and error recovery before opening a pull request.

## Develop Go plugins

1. Use the [event model](../data-model-golang.md) and the plugin's responsibilities to choose the appropriate interface from [pkg/pipeline](https://github.com/alibaba/loongcollector/tree/main/pkg/pipeline).
2. Register a factory with [Add*Creator](https://github.com/alibaba/loongcollector/blob/main/pkg/pipeline/plugin.go) in `init`. Initialize defaults separately for each new instance.
3. Add the import to `plugins.common`, `plugins.linux`, or `plugins.windows` in [plugins.yml](https://github.com/alibaba/loongcollector/blob/main/plugins.yml). Run `make import_plugins` and check the generated files. Avoid direct edits to generated code under `plugins/all`.
4. Follow [Development environment](../development-environment.md) to build and test the plugin in context. Add tests and run `make lint`. Use the [logger](plugin-debug/logger-api.md) and [internal metrics API](plugin-debug/plugin-self-monitor-guide.md) to instrument the plugin.
5. Open a pull request with verification steps and results.

The following guides cover the individual interfaces and build procedures.

* [Write a Go input](extended-plugins/how-to-write-input-plugins.md)
* [Write a Go processor](extended-plugins/how-to-write-processor-plugins.md)
* [Write a Go aggregator](extended-plugins/how-to-write-aggregator-plugins.md)
* [Write a Go flusher](extended-plugins/how-to-write-flusher-plugins.md)
* [Write a Go extension](extended-plugins/how-to-write-extension-plugins.md)
* [Plugin configuration guidelines](extended-plugins/principles-of-plugin-configuration.md)
* [Develop a private plugin outside the repository](extended-plugins/how-to-write-external-plugins.md)
* [Select plugins to include in a build](extended-plugins/how-to-custom-builtin-plugins.md)

## Write documentation

Start with [Generate plugin documentation](plugin-docs/how-to-generate-plugin-docs.md), then check the parameters, defaults, versions, and sample output against the [plugin documentation guidelines](plugin-docs/plugin-doc-templete.md). Add links to the category pages, [plugin overview](../../plugins/overview.md), and [table of contents](../../SUMMARY.md) in Chinese and English. Check that page paths and order match across languages.
