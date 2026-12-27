# Select plugins to include in a build

## How the build selects plugins

The build tool selects packages for the Go shared library from [plugins.yml](https://github.com/alibaba/loongcollector/blob/main/plugins.yml) and the optional `external_plugins.yml`. Running `make import_plugins` invokes [tools/builder](https://github.com/alibaba/loongcollector/blob/main/tools/builder/main.go) to generate blank imports in [plugins/all](https://github.com/alibaba/loongcollector/tree/main/plugins/all). Go executes each package's plugin registration code during initialization. Edit the manifest and leave generated files to the build tool.

This minimal manifest illustrates Go plugin selection. To reduce a real build, start with the default manifest and keep all plugins required by the system and your pipelines.

```yaml
plugins:
  common:
    - import: github.com/alibaba/ilogtail/plugins/input/mock
    - import: github.com/alibaba/ilogtail/plugins/aggregator/context
    - import: github.com/alibaba/ilogtail/plugins/flusher/stdout
  linux: []
  windows: []
  debug: []
```

| Field | Purpose |
| --- | --- |
| plugins.common | Packages imported on all platforms. |
| plugins.linux, plugins.windows | Packages imported only on Linux or Windows builds, respectively. |
| plugins.debug | Packages imported with the `debug` build tag. |
| import | Go package path. For an external module, the default is the module path in `gomod`. |
| gomod | External module path and version separated by a space, for example `example.com/my_plugins v1.0.0`. |
| path | Use with `gomod` to add a local `replace` directive. The build environment must be able to access the directory. |
| project.replaces | Additional Go module replacements. Use `go.mod` syntax, for example `original/module => target/module version`, omitting the `replace` keyword. The builder rewrites the module file from a template and applies these replacements only if at least one plugin in the merged configuration specifies `gomod`. |
| project.go_envs | Go environment settings persisted through `go env -w`. |
| project.git_configs | Settings written with `git config --global`. |

The builder prints the configuration. Use `project` settings only in an isolated build environment to avoid changing your personal settings. Keep passwords and tokens out of the files. See [Develop a private plugin outside the repository](how-to-write-external-plugins.md) for a complete example.

## Customize the plugin set

### Option 1. Edit the default `plugins.yml` or `external_plugins.yml` file

Edit `plugins.yml` to add or remove packages. To add private plugins while retaining the defaults, create `external_plugins.yml` at the repository root. The builder appends plugin groups and replacement rules in file order. Go environment variables and Git settings in a later file override values with the same name in earlier files.

### Option 2. Supply custom files

`PLUGINS_CONFIG_FILE` overrides the default file list. Use paths relative to the repository root and separate multiple files with commas and no spaces. The build checks local paths first and skips missing files. Download remote files in advance. For container builds, place the configuration in the build context.

In a separate development copy, save the YAML above as `custom_plugins.yml` at the repository root. Run these commands and inspect the generated imports.

```bash
(
  set -eu
  test -s custom_plugins.yml
  make import_plugins PLUGINS_CONFIG_FILE=custom_plugins.yml
  grep -F '"github.com/alibaba/ilogtail/plugins/input/mock"' plugins/all/all.go
)
```

Both `make import_plugins` and `make plugin_local` invoke the builder and run `go mod tidy` and `go mod download` against the selected module file. Check `go.mod` and `go.sum` for changes even if the builder skipped the template rewrite.

To extend the default set, specify `PLUGINS_CONFIG_FILE=plugins.yml,custom_plugins.yml` and put only additions in the custom file. Check the imports, then follow the [build instructions](../../../installation/sources/build.md) with the same `PLUGINS_CONFIG_FILE`. After the final build, check the generated files again for the required packages. A missing or empty plugin list can still result in a successful exit. To restore the defaults, rerun `make import_plugins` and review changes to the module and generated files.
