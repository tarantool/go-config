# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/)
and this project adheres to [Semantic
Versioning](http://semver.org/spec/v2.0.0.html) except to the first release.

## [Unreleased]

### Added

* `config.WithTemplateVariables` enables single-pass template substitution after
  inheritance in `Effective` and `EffectiveAll`. Providers return string variables
  derived from the entity path; later providers win. Unknown placeholders are
  preserved exactly, while known empty values remove their placeholders.
  Substitution covers string leaves and mapping keys, including nested YAML
  mappings and sequences. Go containers stored as whole leaf values stay unchanged.
* The Tarantool builder registers `instance_name`, `replicaset_name` and
  `group_name`. `tarantool.TemplateVariables` exposes the same path-based provider
  for generic builders. 
* `tree.Node.TypeFixed` and `SetTypeFixed` record whether the source fixed the
  type of a node's value; `tree.ErrFixedTypeString` reports a string with a
  fixed type decoded into a bool or a number.
* `collectors.NewYamlFormatWithOptions` accepts YAML parser options.
  `collectors.EmptyAsString` reads a scalar with no content (`key:`, a `- `
  item) as "" instead of null, while `~` and `null` stay null.
* `collectors.WithTarantoolParserFormatting` enables Tarantool scalar rules:
  `020` is decimal `20`, and numbers containing underscores stay strings.
  Plain `yes` and `no` become booleans, other cases, quoted and explicitly
  string-tagged values stay strings. Boolean parsing is case-sensitive,
  matching Tarantool. Parsed strings retain their type during schema validation
  and typed decoding. Empty scalars (`key:`) are read as "", while
  explicit `~` and `null` stay null. The default YAML format keeps its existing
  scalar rules.
* Added a schema-backed YAML syntax parser for editor operations. It preserves
  incomplete YAML in a tree-sitter syntax tree (TNTP-10384).
* Added source coordinates through `syntax.Position` and `syntax.Range`.
  CST navigation and JSON Schema traversal remain private to `syntax`.
* Added JSON Schema completion through `Tree.Completion`, with
  property and scalar suggestions, insertion text, and replacement ranges.
  Completion supports nested mappings, sequences, and incomplete YAML
  (TNTP-10385, TNTP-10386).
* Added YAML hover through `Tree.Hover`, returning field metadata and source
  ranges. Hover supports nested mappings, sequences, and incomplete YAML,
  and preserves JSON Schema alternatives, enum values, constants, defaults,
  and deprecation metadata (TNTP-10385).

### Changed

* The Tarantool builder reads a `TT_*` or `TT_*_DEFAULT` value as the type
  the schema gives its path, by the rules of Tarantool's env source, instead
  of always storing a string, so `Get`, `Effective`, merging and validation
  see it as if a file had set it. `TT_CONFIG_ETCD_ENDPOINTS=a,b` (or
  `'["a","b"]'`) is now a `[]any` that replaces a file's endpoints whole,
  `TT_IPROTO_LISTEN='[{"uri":"127.0.0.1:3301"}]'` validates and reads as an
  array of maps, `TT_LABELS=k=v,k2=v2` is a map, booleans accept
  `true`/`false` in any case and `1`/`0`, numbers parse, and a string field
  keeps `123` a string through validation. An empty value is unset, as in
  Tarantool, instead of overriding with "". A value that cannot be read as
  its type stays the raw string and fails validation as before. With
  `WithoutSchema` values stay strings.
* Effective inheritance reuses unchanged source branches and copies only changed
  parents, including exclusion and deletion paths. Mutable writes detach their
  tree and overlay, preserving previously returned views.
* Template expressions use a bounded index per configuration version and sparse
  expansion after inheritance. Variable providers run on every effective view.
* The Tarantool builder enables `collectors.WithTarantoolParserFormatting`
  for YAML from files, directories and storage.
* The Tarantool builder reads an empty YAML value as "", the way Tarantool's
  own YAML decoder does, so it validates the config as Tarantool does:
  `console:` is rejected as a string where an object is expected instead of
  being coerced to `{}` and accepted, and an empty string field such as
  `console.socket:` is accepted instead of rejected as null. `console: ~`
  keeps being accepted.

* A quoted YAML scalar is a string: `key: "false"` no longer decodes into a
  bool or a number with `Get`, and a JSON Schema expecting a boolean, integer
  or number rejects it instead of coercing it. The same holds for block
  scalars and explicitly tagged ones. Plain scalars and values from sources
  without types, such as environment variables, convert as before, and a
  value that overrides a quoted one converts according to its own source.

* The YAML collector sets `Range` on every node, mappings and sequences
  included, and `Range.End` now points just past the node's last character
  instead of repeating `Range.Start`. An alias gets the range of the alias
  itself rather than of its anchor.
* Source ranges reach the tree the `Builder` validates, so validation errors
  from `config.Builder` and `tarantool.New()` point at the offending YAML
  instead of 0:0.
* The JSON Schema validator no longer reports the summary errors of
  `properties`, `items`, `$ref` and similar keywords on top of the error they
  summarize: one bad value is reported once, where it is.

### Fixed

* Inheritance with an explicit append strategy treats null as a replacement
  value instead of panicking when checking whether it is a slice.
* The YAML collector rejects an anchor that contains an alias to itself and a
  document that expands aliases far beyond its size, as yaml.v3's decoder
  does, instead of recursing forever or building an exponential tree.
* A map whose keys are numbers, such as `labels: {"1": x}` in YAML, in a
  `TT_LABELS` variable or in a Go map of `collectors.NewMap`, stays a map
  instead of turning into an array. The merge takes the arrays from the tree
  a value comes from (the new `PathArrays` of a value built by
  `tree.NewValueOnPath`) and guesses them from the keys only for a value that
  does not tell. `collectors.Env` and `collectors.Mock`, which build their
  trees from bare key paths, still read a number as an array index.
* An empty map merged over a map adds nothing to it, as Tarantool merges
  maps: `TT_LABELS='{}'` leaves the labels of the config file as they are,
  and so does `labels: {}` of an instance for the labels it inherits, where
  the empty map replaced them with null. An empty map with nothing under it
  reads back as an empty map, not as null.
* Null is no value in a merge, as in Tarantool: `failover: null` of an
  instance in the config file leaves the failover of the global scope, of
  the config storage or of `TT_*_DEFAULT`, where null replaced it. The
  merged config and the effective configs read it so; a key that only null
  sets is still null.

## [v2.0.1] - 2026-08-25

This release bumps the project path to `github.com/tarantool/go-config/v2`.

### Changed

* Changed project path to `github.com/tarantool/go-config/v2`.

## [v2.0.0] - 2026-08-25

This release migrates the storage integration from
`github.com/tarantool/go-storage` v1 to
[`github.com/tarantool/go-storage/v2`](https://github.com/tarantool/go-storage)
v2.0.0, and bumps the minimum Go version to 1.26.5. It's a breaking change for
callers of `tarantool.Builder.WithStorage`, `collectors.NewStorage`, and
`collectors.NewStorageSource`.

### Changed

* Migrated from `github.com/tarantool/go-storage` v1 to
  `github.com/tarantool/go-storage/v2` v2.0.0. `tarantool.Builder.WithStorage`
  and `collectors.NewStorage` now take an `*integrity.Store[[]byte]` (was
  `*integrity.Typed[[]byte]`), and `collectors.NewStorageSource` now returns
  an error, since namespace prefixing and namer construction can fail
  (`storage.Prefixed`, `namer.New`) (#87).

* Bumped the minimum Go version from 1.25.0 to 1.26.5.

## [v1.5.0] - 2026-08-05

The release adds schema-aware coercion for JSON-Schema validation: null
values are coerced to the container shape the schema expects, and string
scalars from environment collectors are parsed into the expected
boolean/integer/number types, with a configurable `NullCoercion` policy.
Struct decoding now honors the yaml `inline` tag option, and `tree.ToAny`
no longer turns null leaves into empty maps.

### Added

* Decoding a `tree.Value` into a struct now honors the yaml `inline`
  tag option: a field tagged `,inline` that is anonymous or has no
  explicit name is decoded from the parent map, flattening embedded
  structs instead of looking them up under a nested key (#82).

* Schema-aware null coercion for JSON-Schema validation. Empty (null)
  values are coerced to `{}` where the schema expects an object and `[]`
  where it expects an array (resolving `$ref` and `allOf`/`anyOf`/`oneOf`).
  The ambiguous scalar case is governed by a configurable
  `jsonschema.NullCoercion` policy — `NullLeave` (default), `NullDrop`
  (treat empty as unset) or `NullZero` (typed zero value) — set
  per-validator via `jsonschema.WithNullCoercion`, per-build via
  `Builder.WithJSONSchema` options or `tarantool.Builder.WithNullCoercion`,
  or globally via `jsonschema.DefaultNullCoercion` (#81).

* Schema-aware scalar coercion for JSON-Schema validation. When the schema
  at a location expects a scalar type (`boolean`, `integer` or `number`)
  but the value is a string — the shape environment-variable collectors
  produce — the string is parsed into that type before validation
  (resolving `$ref` and combinators). A string is coerced only when the
  schema does not also permit `string` (a `["boolean", "string"]` union
  keeps the string) and only when it parses; an unparsable string is left
  unchanged so validation still reports a type error. Like null coercion
  this rewrites the validation copy only, not the config tree. This lets a
  strict `{"type": "boolean"}` field accept `MYAPP_FLAG=true` from the env
  collector without widening the schema to a string union (#84).

* Embedded Tarantool JSON Schemas now include versions 3.6.4, 3.7.1, and
  3.8.0 (#83).

### Changed

* Updated the `github.com/tarantool/go-storage` dependency from a
  development pseudo-version to the v1.6.1 release (#86).

### Fixed

* `tree.ToAny` no longer converts a null scalar leaf into an empty
  `map[string]any{}`. An empty YAML value (e.g. `key:`) parses to such a
  leaf, so it was materialized as an object and JSON-Schema validation
  rejected it as `object but should be string/array`. It now yields
  `nil`, matching `nodeToValue`. Empty mappings (`{}`) and empty
  sequences (`[]`) keep their respective shapes (#81).

## [v1.4.0] - 2026-06-09

This release makes `MergeDeep` the default inheritance merge strategy (was
`MergeReplace`), so a higher-priority scope or layer that sets a single
sub-key no longer drops sibling sub-keys, and enforces `WithNoInheritFrom`
exclusions at every depth of a scope's subtree. It also fixes a family of
merge and value-conversion bugs — arrays stay opaque under deep-merge,
`MutableConfig.Set`/`Merge` preserve maps and slices as subtrees, and
`MarshalYAML` preserves sibling order and quotes YAML 1.1-ambiguous tokens.
Finally, it embeds Tarantool config schemas 3.3.5, 3.5.2, and 3.6.3.

### Added

* Embedded Tarantool JSON Schemas now include versions 3.3.5, 3.5.2, and
  3.6.3 (#77).

### Changed

* The default inheritance merge strategy is now `MergeDeep` (was
  `MergeReplace`). A higher-priority scope or layer that sets only one
  sub-key of a map no longer drops sibling sub-keys contributed by a
  lower-priority scope or layer, aligning single-loader scope-chain
  resolution with the cross-loader invariant documented on
  `accumulateLayerResult`. Explicit `WithInheritMerge(key, MergeReplace)`
  still means wholesale replace (#76).
* `WithNoInheritFrom` (and `WithNoInherit`) prefix exclusions are now
  enforced at every depth of a scope's subtree, not just on the layer's
  top-level keys. Nested-path exclusions like
  `WithNoInheritFrom(Global, "credentials/users")` now actually fire under
  the new default deep merge (#76).

### Fixed

* Explicit `WithInheritMerge(key, MergeReplace)` now wholesale-replaces map
  values consistently in both single-loader scope-chain resolution and
  cross-loader accumulation. Previously `accumulateLayerResult` silently
  recursed into map nodes for `MergeReplace`, contradicting the constant's
  docstring and producing different effective views for the same explicit
  user opt-in depending on whether the conflict came from two scopes or two
  loaders (#76).
* `mergeNodeValue` (collector-side merge) now uses `isMapNode` to detect
  maps instead of `!IsLeaf`, so an array node followed by a map value no
  longer becomes a hybrid node carrying both the array flag and
  string-keyed children. Replacements (scalar, slice, or a map overwriting
  an array) also drop the `isArray` flag (#76).
* Default deep-merge no longer index-merges arrays nested inside merged
  maps. A higher-priority `iproto/listen: [a, b]` nested under a deep-merged
  `iproto` now fully replaces a lower-priority `iproto/listen: [x, y, z]`
  instead of leaking the orphan `z` into the effective view. Both
  `deepMergeNodes` (inheritance) and `mergeTreeInto` (cross-loader) gate on
  `isMapNode` instead of `!IsLeaf` so arrays stay opaque (#76).
* `MutableConfig.Set` now preserves map and slice values as configuration
  subtrees, and `MutableConfig.Merge` keeps YAML sequences as sequences when
  merging them into a path that does not exist yet (#75).
* `MarshalYAML` now preserves the relative order of map-valued siblings, which
  was previously lost when collectors flattened nested maps to leaf paths
  (#75).
* Map-valued mutations via `MutableConfig.Set` now emit child keys in a
  deterministic, sorted order instead of Go's randomized map iteration order
  (#75).
* `MarshalYAML` now quotes unquoted source tokens that are strings under the
  YAML 1.2 core schema but booleans/nulls under YAML 1.1 (`off`, `on`, `yes`,
  `no`, ...), so re-emitted documents are not misread by YAML 1.1 loaders such
  as libyaml (#75).
* `nodeToValue` now reports an empty array node as an empty `[]any{}` slice
  instead of `nil`, and preserves a slice assigned directly to an array node's
  `Value` (with no child nodes) instead of flattening it to an empty slice
  (#79).

## [v1.3.0] - 2026-05-19

This release changes how `Effective` resolves values — loader priority now
outranks inheritance-scope depth — and adds the `collectors.Struct`
reflection collector. It also aligns Tarantool source precedence with the
documentation (file > storage), lazy-loads embedded schemas, and fixes
parameter substitution in JSON Schema validation errors.

### Added

* `collectors.Struct` reads configuration directly from a Go struct via
  reflection, honoring `config` struct tags (falling back to `yaml`), the
  `-` skip directive, and the `omitempty` and `inline` options.
  `collectors.StructToMap` exposes the same struct → `map[string]any`
  conversion for standalone use (#63).

### Changed

* `Config.Effective`, `MutableConfig.Effective`, and `EffectiveAll` now
  resolve a leaf entity by folding loaders in priority order (`env >
  storage > file > env-default`, with runtime `MutableConfig` mutations
  highest), so a higher-priority loader's value wins over a lower-priority
  loader's value set at a deeper inheritance scope (`global → group →
  replicaset → instance`). Previously scope depth always dominated loader
  priority, so e.g. an env var routed to the global scope lost to a YAML
  value set per instance. Single-collector configs and global-scope-only
  keys are unaffected (#64).
* Embedded Tarantool JSON Schemas are now decompressed and compiled lazily
  on first use instead of at package init, cutting startup time and memory
  use for callers that touch only one schema version or none (#57).

### Fixed

* `tarantool.New()` now honors the documented source precedence
  (file > storage): values from a local YAML file are no longer silently
  overridden by centralized storage (#61).
* JSON Schema validation errors now substitute their parameters instead of
  showing literal `{received}`/`{expected}`/`{properties}` placeholders for
  enum, type, and properties violations (#60).

## [v1.2.0] - 2026-05-05

This release adds a thread-safe mutable configuration API with snapshots
and validation rollback, deferred validation so callers can assemble
partial configs and validate them later, and YAML round-trips that
preserve key ordering, scalar style, and comments. Embedded Tarantool
schemas now cover the 3.0.x – 3.2.x line in addition to 3.3.x – 3.7.x.

### Added

* Thread-safe `MutableConfig` mutation API: `Set`, `Merge`, `Update`,
  and `Delete` validate the resulting tree and roll back on failure.
  Reads are concurrency-safe, and `Snapshot` returns a deep-copied
  `Config` so a long-lived reader can keep a stable view while other
  goroutines mutate the live tree (#45, #50).
* Deferred validation: `Builder.WithoutValidation` skips the Build-time
  validation pass while keeping the validator attached, and the new
  `Config.Validate` / `MutableConfig.Validate` methods run it on demand
  — useful when assembling a configuration from multiple sources before
  enforcing the schema. `tarantool.Builder.WithoutValidation` mirrors
  this so schema-aware env-var routing still works on intentionally
  partial bootstrap configs (#52, #54).
* `Config.MarshalYAML` and `Config.String` now produce YAML that
  preserves key ordering, scalar quoting style, and comments from the
  source document, so write-back paths no longer lose hand-edited
  formatting (#47).
* Embedded Tarantool JSON Schemas now cover versions 3.0.0 – 3.2.1 in
  addition to the previously shipped 3.3.0 – 3.7.0 (#51).

### Fixed

* Bump `google.golang.org/grpc` to v1.79.3 to fix GO-2026-4762
  (authorization bypass via missing leading slash in `:path`) (#53).
* Bump `go.opentelemetry.io/otel/sdk` to v1.40.0 to fix GO-2026-4394
  (arbitrary code execution via PATH hijacking) (#53).

## [v1.1.0] - 2026-04-29

This release ships offline JSON Schema validation by default with embedded
schemas for Tarantool 3.3.0 – 3.7.0, makes the Storage collector strict about
parse errors, and includes fixes for env-var resolution, tree merging, and
nil-input handling on the builder. `collectors.NewSource` and
`tarantool.New()` defaults change in backward-incompatible ways — see below.

### Added

* Offline JSON Schema validation with embedded schemas for Tarantool
  3.3.0 – 3.7.0, plus opt-in HTTP fetching via `WithSchemaURLDefault`,
  `WithSchemaURL`, `WithHTTPClient`, and `DefaultSchemaURL` (#27).
* `collectors.Storage.WithSkipInvalid(bool)` to silently skip documents that
  failed to parse, restoring the pre-1.1 lenient behavior (#29).
* `tarantool.Builder.WithEnvIgnore(patterns ...string)` accepts shell-glob
  patterns for env-var names to drop before the env transform runs (#30).

### Changed

* `collectors.NewSource` now takes `ctx context.Context` as its first argument.
  Previously the function created `context.Background()` internally; callers
  must now supply a context, which is forwarded to `DataSource.FetchStream`.
  Migrate `NewSource(src, fmt)` to `NewSource(ctx, src, fmt)`. This is a
  breaking change (#27).
* `tarantool.New()` now uses the newest embedded JSON Schema by default
  instead of fetching
  `https://download.tarantool.org/tarantool/schema/config.schema.json` at
  `Build()` time, and schema selectors on `tarantool.Builder` are now mutually
  exclusive. This is a breaking change in default behavior (#27).
* `collectors.Storage` is now strict by default: a document whose value fails
  to parse causes `Collectors` to return an error wrapping `ErrFormatParse`
  that identifies the offending storage key, instead of being silently
  dropped. Use `WithSkipInvalid(true)` to restore the previous lenient
  behavior (#26).
* Remove redundant `roles` merge strategy from `tarantool.Builder` defaults
  since `MergeReplace` is already the default inheritance behavior (#34).
* Remove hardcoded `leader` exclusion from `tarantool.Builder` default
  inheritance options so `leader` is now inherited down the hierarchy like
  other keys. Users who need the old behavior can opt out via
  `WithInheritanceOption(config.WithNoInherit("leader"))` (#36).

### Fixed

* Fix empty YAML mappings (`{}`) being silently dropped during parsing,
  which caused `EffectiveAll()` to miss leaf entities with empty configs (#32).
* Preserve `isArray` flag when merging numeric children into the config tree,
  so YAML sequences are correctly represented as arrays after inheritance
  resolution (#34).
* Env vars with compound schema keys (e.g. `TT_AUDIT_LOG_NONBLOCK`,
  `TT_WAL_QUEUE_MAX_SIZE`, `TT_REPLICATION_FAILOVER`) now resolve to the
  correct config path when a JSON schema is supplied (#31).
* `Builder.AddCollector`, `Builder.Build`, `Builder.WithValidator`,
  `Builder.WithJSONSchema`, `Builder.MustWithJSONSchema`, `Builder.WithMerger`,
  and `Builder.WithInheritance` no longer panic on nil inputs (#39).

## [v1.0.0] - 2026-03-10

Initial release of go-config library.

### Added

* Configuration tree API with hierarchical data storage and safe value
  retrieval.
* Builder pattern for assembling configuration from multiple sources with
  priority-based merging.
* Collectors for reading configuration from: in-memory maps, YAML/JSON files,
  directories, environment variables, and key-value storage (etcd via go-storage).
* Hierarchical inheritance system: define multi-level hierarchies (e.g.,
  global → group → replicaset → instance) with configurable merge strategies
  (replace, append, deep).
* Flexible merging with customizable Merger interface and default
  last-write-wins semantics.
* JSON Schema validation support for configuration integrity checking.
* Order preservation for deterministic key ordering when serializing
  configuration.
* Tarantool-specific builder with predefined defaults for Tarantool cluster
  configuration (env prefix, inheritance rules, schema validation).
* Storage integration with integrity verification via hash validation and
  signature checking.
* Watcher interface for reactive change notifications from storage backends.
* KeyPath type for configuration key manipulation with wildcard pattern support.
* MutableConfig for runtime configuration modifications with validation.
