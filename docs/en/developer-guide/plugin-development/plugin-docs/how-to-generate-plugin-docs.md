# Generate plugin documentation

## Usage

[`pkg/doc`](https://github.com/alibaba/loongcollector/tree/main/pkg/doc) can generate draft Markdown from Go structs. Each object must implement `Description() string`. Register documentation objects with `doc.Register` and write the index and detail pages to a target directory with `doc.Generate`. Registering documentation and registering a plugin at runtime are separate steps.

The generator includes only exported fields with a nonempty `comment` tag. It applies `yaml`, `json`, and `mapstructure` tags in that order, with each nonempty tag overriding the previous name. It uses the entire tag string, which can include options such as `,omitempty`. Defaults come from the registered instance and are JSON-encoded. Check for conditional defaults in the plugin constructor and `Init`.

Save the following example as `doc_example/main.go` in a temporary directory at the repository root. Use an example object without sensitive settings.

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

The generated `input/example.md` contains the following text.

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

## Submit documentation

Follow the [plugin documentation guidelines](plugin-doc-templete.md) to add supported versions, event types, required fields and conditions, units, limits, a complete configuration, and actual output. Update the corresponding plugin lists and table of contents. Check the worktree and commit only the edited documentation and source files intended for maintenance.
