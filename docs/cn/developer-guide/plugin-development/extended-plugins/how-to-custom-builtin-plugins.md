# 如何自定义构建产物中默认包含的插件

## 插件引用机制

构建工具根据 [plugins.yml](https://github.com/alibaba/loongcollector/blob/main/plugins.yml) 和可选的 `external_plugins.yml` 选择编入 Go 插件库的包。`make import_plugins` 调用 [tools/builder](https://github.com/alibaba/loongcollector/blob/main/tools/builder/main.go)，在 [plugins/all](https://github.com/alibaba/loongcollector/tree/main/plugins/all) 生成匿名导入。Go 初始化这些包时会执行插件注册代码。请修改引用配置，保留生成文件供构建工具管理。

下例展示一个精简的引用文件，仅用于说明 Go 插件选择方式。实际裁剪时应从默认文件出发，保留系统使用的插件和采集配置依赖的插件。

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

| 字段 | 用途 |
| --- | --- |
| plugins.common | 所有平台都会导入的包。 |
| plugins.linux、plugins.windows | 分别只在 Linux、Windows 构建中导入。 |
| plugins.debug | 启用 `debug` 构建标签时导入。 |
| import | Go 包路径。外部模块省略此项时默认使用 `gomod` 的模块路径。 |
| gomod | 外部模块路径和版本，以空格分隔，例如 `example.com/my_plugins v1.0.0`。 |
| path | 配合 `gomod` 添加本地 `replace`，仅在执行构建的环境能访问该目录时使用。 |
| project.replaces | 额外的 Go 模块替换规则，每项使用 `原模块 => 目标模块 版本` 等 `go.mod` 语法，省略 `replace` 关键字。仅当合并后的配置中至少有一个插件指定了 `gomod` 时，构建工具才会按模板重写模块文件并应用这些替换规则。 |
| project.go_envs | 通过 `go env -w` 持久写入的 Go 环境变量映射。 |
| project.git_configs | 通过 `git config --global` 写入的配置映射。 |

构建工具会打印配置。请在隔离的构建环境中使用 `project` 设置，避免更改个人环境。不要在文件中嵌入密码或访问令牌。外部模块的完整示例见[如何开发外部私有插件](how-to-write-external-plugins.md)。

## 自定义构建产物中包含的插件

### 方式一：修改默认的 `plugins.yml` 或 `external_plugins.yml` 文件

修改 `plugins.yml` 可以增删已有包。新增私有插件时，可以在仓库根目录创建 `external_plugins.yml`，保留默认插件集合。构建工具按顺序追加各组插件和替换规则，后一个文件中同名的 Go 环境变量和 Git 设置覆盖前一个文件中的值。

### 方式二：自定义文件

`PLUGINS_CONFIG_FILE` 覆盖默认的文件列表。路径以仓库根目录为基准，多个文件用英文逗号分隔，逗号两侧不加空格。构建入口会先检查本地文件是否存在，缺失的路径会被跳过。请先将远程文件保存到本地。容器构建时应将配置放在构建上下文中。

例如，在独立的开发副本中将上面的 YAML 保存为根目录下的 `custom_plugins.yml`，执行以下命令并核对实际生成的导入。

```bash
(
  set -eu
  test -s custom_plugins.yml
  make import_plugins PLUGINS_CONFIG_FILE=custom_plugins.yml
  grep -F '"github.com/alibaba/ilogtail/plugins/input/mock"' plugins/all/all.go
)
```

`make import_plugins` 和 `make plugin_local` 都会调用构建工具，在选定的模块文件上执行 `go mod tidy` 和 `go mod download`。即使跳过模板重写，也要检查 `go.mod` 和 `go.sum` 的变化。

若要在默认集合上追加插件，使用 `PLUGINS_CONFIG_FILE=plugins.yml,custom_plugins.yml`，并确保自定义文件仅包含新增项。确认导入列表后，按[编译说明](../../../installation/sources/build.md)使用相同的 `PLUGINS_CONFIG_FILE` 构建。最后一次构建后再检查所需包是否出现在生成文件中。清单缺失或为空时，构建命令仍可能成功退出。切回默认配置时重新执行 `make import_plugins`，并检查模块文件和生成文件的差异。
