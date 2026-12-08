# 注释注解

Nemo 通过 Gosr 源码 Schema 注解选择需要生成配置绑定方法的类型。
`nemoctl` 使用共享源码编译器解析定义、验证用法，再生成绑定方法。
Schema 发现不执行应用代码；运行时绑定调用生成的 Go 方法。

```mermaid
flowchart TB
    A["// +at:props:ConfigurationProperties:prefix=app"] --> G["nemoctl generate"]
    T["property / default / required 标签"] --> G
    G --> O["zz_nemo.gen.go<br/>BindProperties / PropertyPrefix"]
    O --> B["binding.Bind[Config](snapshot, prefix)"]
    S["Environment 快照"] --> B
```

## 支持的注解 {#annotations}

| 注解 | 目标 | 属性 | 生成方法 |
| --- | --- | --- | --- |
| `+at:props:ConfigurationProperties:prefix=<prefix>` | 命名、非泛型的结构体声明 | 必需的字符串；显式空值表示根路径，非空值必须是合法的 gosr 属性键 | `BindProperties` 和 `PropertyPrefix` |

Schema 定义位于 `github.com/longxi-go/gosr/pkg/annotation/props`，
`props` 内置目录注册该包中的 `ConfigurationProperties`。`prefix` 没有默认值，也不支持整值简写。
将注解写入类型文档注释，放在声明的正上方：

```go
// +at:props:ConfigurationProperties:prefix=app
type Config struct {
    Name     string   `property:"name" required:"true"`
    Port     int      `property:"http.port" default:"8080"`
    Database Database `property:"database"`
    Local    string   `property:"-"`
}

type Database struct {
    Host string `property:"host" default:"localhost"`
}
```

`Name` 绑定 `app.name`，`Port` 绑定 `app.http.port`，`Database.Host` 绑定
`app.database.host`。生成器会处理本地嵌套结构体，无须为每个嵌套类型添加注解。
`Local` 跳过绑定；绑定已有目标时保留其原值。

显式传入空字符串，可生成默认绑定根路径的 Binder：

```go
// +at:props:ConfigurationProperties:prefix=""
```

所有注解用法均须采用 `+at:命名空间:注解引用`。自定义定义统一使用 `custom`，不限定包的类型名只查当前 Go 包，
别名和完整路径引用也须保留命名空间。隐式 `value` 不对应 Go 字段，不能替代 `prefix`。
`注解引用="x"` 是 `注解引用:value="x"` 的简写。

## 源码 Schema 与文件内导入 {#source-schemas}

`+at:` 应用 Schema。短名与显式限定的引用解析为相同的包路径/类型身份，
同时使用两种拼写仍会触发重复注解诊断。注解导入为当前源码文件绑定别名：

```go
// +annotation:import:alias=cfg,path="github.com/longxi-go/gosr/pkg/annotation/props"
package settings

// +at:props:cfg.ConfigurationProperties:prefix=app
type Config struct {
    Port int `default:"8080"`
}
```

别名只在该文件内有效，与解析字段类型、Go 类型表达式的普通 Go 导入相互独立。
也可以使用完整 Schema 路径：
`+at:props:github.com/longxi-go/gosr/pkg/annotation/props.ConfigurationProperties:prefix=app`。

| 形式 | 等价引用（均使用 `prefix=app`） |
| --- | --- |
| 内置简写 | `+at:props:ConfigurationProperties:prefix=app` |
| 命名空间与文件内别名 | `+at:props:cfg.ConfigurationProperties:prefix=app` |
| 全限定引用 | `+at:props:github.com/longxi-go/gosr/pkg/annotation/props.ConfigurationProperties:prefix=app` |

同一声明选择一种形式即可。一个内置命名空间可以包含多个框架包的定义。
Nemo 包含 Gosr 标准目录（包括 `http`），无需额外配置即可校验
`gosr/pkg/annotation/http` 中的声明。`Request`、`Get` 等简写与完整 Mapping 名称
共用身份和校验规则；Nemo 只为配置根生成绑定代码。
`pkg/codegen.Options.Builtins` 接收附加框架绑定。
多个生成器处理含有附加内置简写的源码时，应向各生成器提供相同目录。
自定义定义在 `custom` 下通过当前包类型名、显式别名或完整路径引用，无须注册内置目录。
`self` 可显式声明为文件内别名，没有预定义含义。
框架注解的显式引用必须属于对应命名空间的注册目录。未知简写或冲突绑定会报错；
注册目录不会启用其他框架的行为。

自定义包通过命名、非泛型的 Go 结构体声明 Schema。最小元数据使用
`github.com/longxi-go/gosr/pkg/annotation/meta` 中的 `Definition`、`Target`、
`Attribute`，需要重复应用时再使用 `Repeatable`。例如，在 `example.com/app`
模块的 `schema/audited.go` 中保存以下定义：

```go
package schema

// Audited declares source metadata for application tooling.
// +at:annotation:Definition
// +at:annotation:Target={struct}
type Audited struct {
    // +at:annotation:Attribute:name=label
    Label string

    // +at:annotation:Attribute:name=enabled,default=false
    Enabled bool
}
```

属性类型由字段的 Go 类型决定，默认要求显式提供属性。`optional=true` 允许省略并保留缺失状态，
不会补造零值；静态 `default` 仅填充省略的值。显式 false、零、空字符串和空列表仍是已提供值。
整值简写统一绑定到 `value`；未声明时，它是可选的字符串元数据，不对应 Go 字段。
显式声明的 `value` 保留其类型和省略策略。`Target` 描述语义声明位置，接收者方法和接口方法
均属于 method，不暴露原始 AST 字段分类。嵌入不会继承属性或注解。
`Repeatable` 允许重复应用，但不放宽使用方的唯一性约束。

配置声明可以同时使用可移植注解与自定义注解：

```go
// +annotation:import:alias=audit,path="example.com/app/schema"
package settings

// +at:props:ConfigurationProperties:prefix=app
// +at:ioc:Component
// +at:custom:audit.Audited:label=settings,enabled=false
type Config struct {
    Port int `default:"8080"`
}
```

Nemo 验证已知的其他领域注解，仅生成配置 Binder；IoC 单独处理注册元数据。
配置绑定与 Bean 构造仍由应用显式调用，配置注解本身不会注册或初始化 Bean。
即使对应领域处理器未运行，未知的定义、别名或属性也会使验证失败。

生成前，Schema 包必须能够通过选定的模块、工作区或 vendor 配置解析。
仅在注释中引用的依赖仍应使用常规 Go 模块命令添加并解析。
生成的依赖源码为后续 `go mod tidy` 保留这些导入；Schema 源码加载不执行其 `init` 函数。

## 多层前缀 {#multi-level-prefixes}

前缀可以包含多个点分段。以下声明将扁平的 Go 结构体绑定到
`company.platform.payment.database` 下的配置：

```go
// +at:props:ConfigurationProperties:prefix=company.platform.payment.database
type DatabaseConfig struct {
    Host string `property:"host" required:"true"`
    Port int    `property:"port" default:"5432"`
}
```

对应的 YAML：

```yaml
company:
  platform:
    payment:
      database:
        host: db.internal
        port: 6432
```

| 字段 | 完整属性键 | 绑定值 |
| --- | --- | --- |
| `Host` | `company.platform.payment.database.host` | `"db.internal"` |
| `Port` | `company.platform.payment.database.port` | `6432` |

生成后，`binding.Bind[DatabaseConfig](snapshot, "")` 使用注解中的前缀。
Go 结构体无须声明 `company`、`platform` 或 `payment` 层的字段；字段标签仍相对于选定前缀。

显式前缀也可以包含多层路径：
`binding.Bind[DatabaseConfig](snapshot, "tenant.eu.payment.database")` 读取
`tenant.eu.payment.database.host` 和 `tenant.eu.payment.database.port`。
前缀按原文匹配，`...` 不表示通配或省略。

## 字段标签 {#field-tags}

字段标签配置生成的 Binder，使用 Go 结构体标签语法，与注释注解分开声明。
类型注解决定是否为该类型生成绑定方法；仅有字段标签不会生成这些方法。

| 标签 | 作用 |
| --- | --- |
| 没有 `property` 标签 | 将完整 Go 字段名转为小写；`DatabaseURL` 映射为 `databaseurl` |
| `property:"http.port"` | 在绑定前缀下使用此相对属性键 |
| `property:"-"` | 排除该字段并保留原值 |
| `default:"8080"` | 属性缺失时解码此字符串 |
| `required:"true"` | 属性和默认值均未提供字段值时失败 |

`required` 仅接受 `true` 或 `false`。默认值适用于标量字段和标量列表，不能替代空字符串、
null 或非法输入。未导出字段必须使用 `property:"-"`。
转换规则、嵌套对象行为和支持的字段类型见[类型化绑定](binding.md)。

## 生成与绑定 {#generate-and-bind}

按[快速开始](quick-start.md)安装 `nemoctl` 后，在应用模块中运行：

```sh
nemoctl generate --roots ./...
nemoctl check --roots ./...
```

包含配置声明的选中包会在 `zz_nemo.gen.go` 中生成绑定方法。
配套的 `zz_annotations.import.gen.go` 使用 `annotation_dependencies` 构建标签保留已使用的
Schema 导入，并记录源码摘要。该文件与 IoC 等 Gosr 源码编译器使用方共享；
各生成器读取包的完整注解集合。应将这两个文件与配置声明一起分发。
依赖包发布自己的生成方法；应用生成过程不写入依赖包或模块缓存。

获取环境快照后，在绑定调用中选择前缀：

| 调用 | 使用的前缀 |
| --- | --- |
| `binding.Bind[Config](snapshot, "")` | 注解中的 `app` |
| `binding.Bind[Config](snapshot, "service")` | 显式指定的 `service` |
| `config.BindProperties(snapshot, "")` | 根路径；直接调用不采用注解的默认前缀 |
| `config.BindProperties(snapshot, "service")` | 显式指定的 `service` |

修改注解、已使用的 Schema 源码、标签或参与绑定的字段后，需要重新生成。
`nemoctl check` 报告过期生成文件，不会重写文件。
包选择、输出所有权和失败行为见[代码生成](generation.md)。

## 使用 go:generate {#go-generate}

需要通过 Go 命令调用生成器时，在配置包的源码文件中添加标准 Go 指令：

```go
//go:generate nemoctl generate --roots .
```

然后运行：

```sh
go generate ./...
```

`PATH` 中必须能找到 `nemoctl`。该指令在所在包的目录中执行，并生成该包的绑定方法。
`go:generate` 属于 Go 指令；`go build` 和 `go test` 不会自动执行它。

## 放置位置与诊断 {#placement-and-diagnostics}

| 声明 | 生成器行为 |
| --- | --- |
| 在包、函数或字段上放置 `+at:props:ConfigurationProperties:prefix` | 拒绝位置不正确的注解 |
| 缺少 `prefix`、未知内置注解/Schema/别名/属性，或重复的规范身份应用 | 返回带源码位置的诊断 |
| 已移除的 `+nemo:` 拼写 | 拒绝；使用源码 Schema 语法 |
| 为类型别名、泛型类型或非结构体类型添加注解 | 拒绝该声明 |
| 非法属性键、格式错误或重复的字段标签、基础类型字段的非法默认值 | 拒绝生成 |

注解只选择 `--roots` 匹配包中的类型，不会触发运行时包扫描。
移除包内最后一个注解后，需要重新生成，以清除已有生成文件中的过时方法和 Schema 导入。
分组类型声明的文档注释适用于其中每个结构体；需要不同前缀时应分别声明类型。

## Schema 的运行时方法 {#runtime-schema-methods}

```mermaid
flowchart LR
    S["自定义 Schema 源码"] --> A["atctl：生成所属包 Identity 方法"]
    A --> D["领域生成器：校验注解"]
    D --> G["应用生成代码"]
    G --> B["Go build"]
```

自定义 Schema 可实现 Gosr 的 `annotation.Annotation`，用于类型化运行时查询。
在其所属模块生成身份方法后，再运行应用生成器：

```sh
atctl generate --roots ./schema/...
nemoctl generate --roots ./...
atctl check --roots ./schema/...
nemoctl check --roots ./...
```

按应用依赖图选择 tools 版本并安装 `github.com/longxi-go/gosr/tools/cmd/atctl`。
`atctl` 管理 `zz_annotations.gen.go`；领域生成器管理自身运行时代码，并共享
`zz_annotations.import.gen.go` 保留生成期依赖。各工具不覆盖其他工具的身份方法。
仅用于源码分析的 Schema 无需生成 Identity 方法。

`+annotation:import:path="example.com/app/schema"` 可省略 `alias`，此时短引用采用包的实际声明名，
不一定为 `schema`。填写 `alias` 时以该属性作为文件内引用名；全限定引用和框架内置简写继续有效。
领域行为由规范 Schema 身份决定，不由别名决定。

Gosr 的 `MetadataContext`、`Find[T]` 和 `FindAll[T]` 查询生成器或元数据提供方准备的记录。
配置绑定不会自动发布运行时注解目录。
具体类型匹配、重复查询、副本和 reader 前置条件见
[Gosr 注解规范](https://longxi-go.github.io/gosr/zh/contracts/annotations/#runtime-annotation-values)。
