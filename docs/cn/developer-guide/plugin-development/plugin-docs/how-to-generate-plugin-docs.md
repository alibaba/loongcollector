# 如何生成插件文档

## 用法

[`pkg/doc`](https://github.com/alibaba/loongcollector/tree/main/pkg/doc) 可根据 Go 结构体生成 Markdown 草稿。对象需实现 `Description() string`。`doc.Register` 注册文档对象，`doc.Generate` 将索引和详情写入指定目录。插件的运行时注册和文档注册分别进行。

仅导出带非空 `comment` 标签的公开字段。字段名称依次套用 `yaml`、`json`、`mapstructure` 标签，后一个非空标签覆盖前一个。生成器直接使用标签字符串，可能包含 `,omitempty` 等选项。默认值取自注册时传入的实例，并通过 JSON 编码。请核对插件构造函数和 `Init` 中的条件默认值。

将以下示例保存为仓库根目录下临时文件夹 `doc_example/main.go`，使用不含敏感配置的示例对象。

```go
package main

import "github.com/alibaba/ilogtail/pkg/doc"

type TestDoc struct {
    Count int `json:"count" comment:"Number of records"`
    Name string `yaml:"name" mapstructure:"source" comment:"Source name"`
    Tags []string `comment:"Labels"`
    ignored bool
}

func (TestDoc) Description() string {
    return "Generate sample records."
}

func main() {
    doc.Register("input", "example", TestDoc{
        Count: 1,
        Name: "demo",
        Tags: []string{"test"},
    })
    doc.Generate("./doc_example/generated")
}
```

```bash
go run ./doc_example
cat doc_example/generated/plugin-list.md
cat doc_example/generated/input/example.md
```

`input/example.md` 的内容如下。

```markdown
# example
## Description
Generate sample records.
## Config
|  field   |   type   |   description   | default value   |
| ---- | ---- | ---- | ---- |
|count|int|Number of records|1|
|source|string|Source name|"demo"|
|Tags|[]string|Labels|["test"]|
```

## 提交文档

按[插件文档规范](plugin-doc-templete.md)补充适用版本、事件能力、必填条件、单位、限制、完整配置和实际输出。更新对应插件列表和目录。提交前检查工作树，只提交整理后的文档和需要维护的源文件。
