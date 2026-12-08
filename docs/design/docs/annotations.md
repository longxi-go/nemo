# Comment annotations

Nemo selects configuration types through Gosr source-defined annotation schemas.
`nemoctl` uses the shared source compiler to resolve definitions and validate
applications before generating binding methods. Schema discovery executes no
application code. Runtime binding calls the generated Go methods.

```mermaid
flowchart TB
    A["// +at:props:ConfigurationProperties:prefix=app"] --> G["nemoctl generate"]
    T["property / default / required tags"] --> G
    G --> O["zz_nemo.gen.go<br/>BindProperties / PropertyPrefix"]
    O --> B["binding.Bind[Config](snapshot, prefix)"]
    S["Environment snapshot"] --> B
```

## Supported annotations {#annotations}

| Annotation | Target | Attribute | Generated methods |
| --- | --- | --- | --- |
| `+at:props:ConfigurationProperties:prefix=<prefix>` | Named, non-generic struct declaration | Required string; explicit empty means root; nonempty values must be valid gosr property keys | `BindProperties` and `PropertyPrefix` |

The schema is declared in `github.com/longxi-go/gosr/pkg/annotation/props`; the
`props` builtin catalog registers `ConfigurationProperties` from that package.
`prefix` has no default and no whole-value shorthand. Place the application in the type's documentation comment,
directly above the declaration:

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

`Name` binds `app.name`, `Port` binds `app.http.port`, and `Database.Host` binds
`app.database.host`. The generator includes local nested structs without requiring
an annotation on each nested type. `Local` is skipped and retains its existing
value when binding an existing target.

Use an explicitly empty argument to generate a binder whose default prefix is
the root:

```go
// +at:props:ConfigurationProperties:prefix=""
```

All annotation applications require `+at:<namespace>:<reference>`. Custom schemas
use `custom`; bare names resolve only in the current Go package, while aliases
and full paths retain that namespace. An undeclared `value`
is optional string metadata, not a Go field or a substitute for `prefix`.
`Reference="x"` abbreviates `Reference:value="x"`.

## Source schemas and file-local imports {#source-schemas}

`+at:` applies a schema. The short name and an explicitly qualified reference
resolve to the same package-path/type identity, so using both does not permit a
duplicate application. An annotation import binds an alias in its source file:

```go
// +annotation:import:alias=cfg,path="github.com/longxi-go/gosr/pkg/annotation/props"
package settings

// +at:props:cfg.ConfigurationProperties:prefix=app
type Config struct {
    Port int `default:"8080"`
}
```

This binding applies only in that file. It is independent of ordinary Go imports,
which resolve field types and referenced Go type expressions. The fully qualified
schema spelling is also valid:
`+at:props:github.com/longxi-go/gosr/pkg/annotation/props.ConfigurationProperties:prefix=app`.

| Form | Equivalent reference (all use `prefix=app`) |
| --- | --- |
| Builtin shorthand | `+at:props:ConfigurationProperties:prefix=app` |
| Namespace and file-local alias | `+at:props:cfg.ConfigurationProperties:prefix=app` |
| Full reference | `+at:props:github.com/longxi-go/gosr/pkg/annotation/props.ConfigurationProperties:prefix=app` |

Choose one form per declaration. A builtin namespace may contain definitions
from several framework packages. Nemo includes Gosr's standard catalogs, including
`http`. HTTP schemas in `gosr/pkg/annotation/http` require no additional catalog;
`Request`/`Get` and their full Mapping names share identity and validation. Nemo
validates these declarations but generates binding only for configuration roots;
`pkg/codegen.Options.Builtins` accepts additional framework bindings. When several
generators process source containing additional builtin shorthand, supply the
same catalogs to each generator. Bare references under `custom` resolve only in
the current Go package; custom schemas require no builtin registration. An explicit
`self` import remains a file-local alias with no predefined meaning. Explicit framework
references must match a definition in their registered namespace. Unknown short
names and conflicting bindings are errors;
registration does not activate another framework's behavior.

A custom package declares schemas as named, nongeneric Go structs. Minimal metadata
uses `Definition`, `Target`, `Attribute` and, when needed, `Repeatable` from
`github.com/longxi-go/gosr/pkg/annotation/meta`. For example, save this definition
as `schema/audited.go` in module `example.com/app`:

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

A field's Go type supplies its property type. Required presence is the default;
`optional=true` preserves omission without inventing a zero value, and a static
`default` fills omission only. Explicit false, zero, empty string and empty list
remain supplied values. Whole-value shorthand binds to `value`; without an
explicit declaration it is optional string metadata with no Go field. Explicit
`value` declarations retain their type, requiredness and defaults. `Target` describes semantic declarations, including
receiver and interface methods; it does not expose raw AST field categories.
Embedding inherits neither attributes nor annotations. `Repeatable` permits
repeated applications but does not relax a consumer's uniqueness rules.

A configuration declaration can use both portable and custom annotations:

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

Nemo validates known foreign annotations and generates only the configuration
binder. IoC processes its registration metadata separately. Configuration binding
and Bean construction remain explicit application operations; a configuration
annotation does not register or initialize a Bean. Unknown definitions, aliases
or attributes fail even when the intended domain processor is inactive.

A schema package must resolve through the selected modules, workspace or vendor
configuration before generation. Add and resolve comment-only dependencies with
normal Go module commands. Generated dependency source retains those imports for
later `go mod tidy`; schema source loading does not run its `init` functions.

## Multi-level prefixes {#multi-level-prefixes}

A prefix can contain multiple dotted segments. The following declaration binds a
flat Go struct to configuration under `company.platform.payment.database`:

```go
// +at:props:ConfigurationProperties:prefix=company.platform.payment.database
type DatabaseConfig struct {
    Host string `property:"host" required:"true"`
    Port int    `property:"port" default:"5432"`
}
```

Corresponding YAML:

```yaml
company:
  platform:
    payment:
      database:
        host: db.internal
        port: 6432
```

| Field | Full property key | Bound value |
| --- | --- | --- |
| `Host` | `company.platform.payment.database.host` | `"db.internal"` |
| `Port` | `company.platform.payment.database.port` | `6432` |

After generation, `binding.Bind[DatabaseConfig](snapshot, "")` uses the annotated
prefix. The Go struct does not need fields for the `company`, `platform` or
`payment` levels. Field tags remain relative to the selected prefix.

An explicit prefix can also have multiple levels:
`binding.Bind[DatabaseConfig](snapshot, "tenant.eu.payment.database")` reads
`tenant.eu.payment.database.host` and `tenant.eu.payment.database.port`.
Prefixes match exact addresses; `...` has no wildcard or abbreviation meaning.

## Field tags {#field-tags}

Field tags configure the generated binder; they are Go struct tags rather than
comment annotations. The type annotation requests binding methods; field tags
alone do not generate methods for a type.

| Tag | Effect |
| --- | --- |
| No `property` tag | Lowercase the complete Go field name; `DatabaseURL` maps to `databaseurl` |
| `property:"http.port"` | Use this relative property key under the binding prefix |
| `property:"-"` | Exclude the field from binding and preserve its value |
| `default:"8080"` | Decode the string when the property is missing |
| `required:"true"` | Fail when neither a property nor a default supplies the field |

`required` accepts only `true` or `false`. Defaults apply to scalar fields and
scalar lists; they do not replace empty strings, null or invalid input. Unexported
fields must use `property:"-"`. Conversion rules, nested-object behavior and
supported field types are specified in [typed binding](binding.md).

## Generate and bind {#generate-and-bind}

After installing `nemoctl` as described in [quick start](quick-start.md), run it
from the application module:

```sh
nemoctl generate --roots ./...
nemoctl check --roots ./...
```

Each selected package with configuration declarations receives binding methods
in `zz_nemo.gen.go`. The companion `zz_annotations.import.gen.go` retains consulted
schema imports behind the `annotation_dependencies` build tag and records schema
source freshness. This file is shared with IoC and other Gosr source-compiler
consumers; each generator reads the complete annotation set for the package.
Include both files with the declarations. Dependencies publish
their own generated methods; application generation does not write into
dependencies or the module cache.

Given a captured environment snapshot, choose the prefix at the binding call:

| Call | Prefix used |
| --- | --- |
| `binding.Bind[Config](snapshot, "")` | `app`, from the annotation |
| `binding.Bind[Config](snapshot, "service")` | Explicit `service` prefix |
| `config.BindProperties(snapshot, "")` | Root; direct calls do not apply the annotation's default prefix |
| `config.BindProperties(snapshot, "service")` | Explicit `service` prefix |

Changing an annotation, consulted schema source, tag or bound field requires regeneration. `nemoctl check`
reports stale generated output without rewriting it. See [code generation](generation.md)
for package selection, output ownership and failure behavior.

## Use go:generate {#go-generate}

To invoke the generator through the Go command, add this standard Go directive to
a source file in the configuration package:

```go
//go:generate nemoctl generate --roots .
```

Then run:

```sh
go generate ./...
```

`nemoctl` must be on `PATH`. The directive runs in its package directory and
generates that package. `go:generate` is a Go directive, not a Nemo annotation;
`go build` and `go test` do not execute it automatically.

## Placement and diagnostics {#placement-and-diagnostics}

| Declaration | Generator behavior |
| --- | --- |
| `+at:props:ConfigurationProperties:prefix` on a package, function or field | Reject as a misplaced annotation |
| Missing `prefix`, unknown builtin/schema/alias/attribute, or duplicate canonical application | Reject with a positioned diagnostic |
| Removed `+nemo:` spelling | Reject; use the source schema syntax |
| Annotated type alias, generic type or non-struct type | Reject the declaration |
| Invalid property key, malformed or duplicate field tags, or invalid primitive-field default | Reject generation |

Annotations select types within the packages matched by `--roots`. They do not
initiate a runtime package scan. Removing the final annotation from a package
requires regeneration to remove obsolete methods and schema imports from the
owned generated files. A grouped type declaration's documentation applies to
each declared struct; use separate declarations when their prefixes differ.

## Runtime Schema methods {#runtime-schema-methods}

```mermaid
flowchart LR
    S["Custom Schema source"] --> A["atctl: owner Identity methods"]
    A --> D["Domain generator: validate annotations"]
    D --> G["Application generated code"]
    G --> B["Go build"]
```

Custom schemas may implement Gosr's `annotation.Annotation` for typed runtime
queries. Generate the methods in their owner module before running the application
generator:

```sh
atctl generate --roots ./schema/...
nemoctl generate --roots ./...
atctl check --roots ./schema/...
nemoctl check --roots ./...
```

Install `github.com/longxi-go/gosr/tools/cmd/atctl` at the tools version selected by
the application's dependency graph. `atctl` owns `zz_annotations.gen.go`; the domain
generator owns its own runtime output and shares `zz_annotations.import.gen.go`
for dependency retention. Neither tool replaces another tool's owner methods.
Schemas used only for source analysis do not require generated Identity methods.

`+annotation:import:path="example.com/app/schema"` may omit `alias`. The short
reference then uses that package's declared name, which can differ from `schema`.
When supplied, `alias` selects the file-local reference name. Full references and
framework builtin shorthand remain available. Domain behavior is selected by
canonical Schema identity, not the alias.

Gosr's `MetadataContext`, `Find[T]` and `FindAll[T]` query records prepared by a
generator or metadata producer. Configuration binding does not automatically publish a runtime annotation catalog.
The [Gosr annotation specification](https://longxi-go.github.io/gosr/contracts/annotations/#runtime-annotation-values)
defines exact type matching, repeated queries, copies and reader prerequisites.
