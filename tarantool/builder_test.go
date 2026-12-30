package tarantool_test

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tarantool/go-config/v2"
	"github.com/tarantool/go-config/v2/collectors"
	"github.com/tarantool/go-config/v2/internal/testutil"
	"github.com/tarantool/go-config/v2/tarantool"
)

func TestNew(t *testing.T) {
	t.Parallel()

	b := tarantool.New()
	require.NotNil(t, b)
}

func TestBuild_ConfigFileOnly(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	writeFile(t, cfgPath,
		"groups:\n  storages:\n    replicasets:\n      s-001:\n        instances:\n"+
			"          s-001-a:\n            iproto:\n              listen: 3301\n")

	ctx := context.Background()

	cfg, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithoutSchema().
		Build(ctx)
	require.NoError(t, err)

	var listen string

	_, err = cfg.Get(config.NewKeyPath(
		"groups/storages/replicasets/s-001/instances/s-001-a/iproto/listen"), &listen)
	require.NoError(t, err)
	assert.Equal(t, "3301", listen)
}

func TestBuild_ConfigDirOnly(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "server.yaml"), "server:\n  port: 8080\n")
	writeFile(t, filepath.Join(dir, "database.yaml"), "database:\n  driver: postgres\n")

	ctx := context.Background()

	cfg, err := tarantool.New().
		WithConfigDir(dir).
		WithoutSchema().
		Build(ctx)
	require.NoError(t, err)

	var port string

	_, err = cfg.Get(config.NewKeyPath("server/port"), &port)
	require.NoError(t, err)
	assert.Equal(t, "8080", port)

	var driver string

	_, err = cfg.Get(config.NewKeyPath("database/driver"), &driver)
	require.NoError(t, err)
	assert.Equal(t, "postgres", driver)
}

func TestBuild_TarantoolParserFormatting(t *testing.T) {
	t.Parallel()

	const (
		data = "leading: 020\ninteger: 1_0\nfloat: 1_0.5\nprefixed: 0x1_0\nempty:\n" +
			"affirmative: yes\nnegative: no\nquoted: \"yes\"\n" +
			"quoted_true: \"true\"\nquoted_false: 'false'\n" +
			"uppercase_yes: YES\ntitle_no: No\ntitle_true: True\nuppercase_false: FALSE\n"
		fileSource     = "file"
		quotedTrueKey  = "quoted_true"
		quotedFalseKey = "quoted_false"
	)

	for _, source := range []string{fileSource, "directory", "storage"} {
		t.Run(source, func(t *testing.T) {
			t.Parallel()

			builder := tarantool.New().WithEnvPrefix("GO_CONFIG_FORMATTING_").WithoutSchema()

			switch source {
			case fileSource, "directory":
				dir := t.TempDir()
				filename := filepath.Join(dir, "config.yaml")
				writeFile(t, filename, data)

				if source == fileSource {
					builder.WithConfigFile(filename)
				} else {
					builder.WithConfigDir(dir)
				}
			case "storage":
				mock := testutil.NewMockStorage()
				testutil.PutIntegrity(mock, "/config/", "app", []byte(data))
				builder.WithStorage(testutil.NewRawTyped(mock, "/config/"))
			}

			cfg, err := builder.Build(t.Context())
			require.NoError(t, err)

			var values map[string]any

			_, err = cfg.Get(config.NewKeyPath(""), &values)
			require.NoError(t, err)
			assert.Equal(t, map[string]any{
				"leading":         int64(20),
				"integer":         "1_0",
				"float":           "1_0.5",
				"prefixed":        "0x1_0",
				"empty":           "",
				"affirmative":     true,
				"negative":        false,
				"quoted":          "yes",
				quotedTrueKey:     "true",
				quotedFalseKey:    "false",
				"uppercase_yes":   "YES",
				"title_no":        "No",
				"title_true":      "True",
				"uppercase_false": "FALSE",
			}, values)

			for _, key := range []string{quotedTrueKey, quotedFalseKey} {
				var boolean bool

				_, err = cfg.Get(config.NewKeyPath(key), &boolean)
				require.Error(t, err, "%s stays a string when decoded into bool", key)
			}

			encoded, err := cfg.MarshalYAML()
			require.NoError(t, err)

			root, err := collectors.NewYamlFormatWithOptions(collectors.WithTarantoolParserFormatting()).
				From(bytes.NewReader(encoded)).Parse()
			require.NoError(t, err)

			for _, key := range []string{
				"affirmative", "negative", "quoted", "uppercase_yes", "title_no", "title_true", "uppercase_false",
				quotedTrueKey, quotedFalseKey,
			} {
				node := root.Get(config.NewKeyPath(key))
				require.NotNil(t, node)
				assert.Equal(t, values[key], node.Value, "after YAML round-trip: %s", key)
			}
		})
	}
}

func TestBuild_MutuallyExclusive(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	_, err := tarantool.New().
		WithConfigFile("/some/file.yaml").
		WithConfigDir("/some/dir").
		WithoutSchema().
		Build(ctx)
	require.ErrorIs(t, err, tarantool.ErrMutuallyExclusive)
}

func TestBuild_EnvOverridesFile(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	writeFile(t, cfgPath, "server:\n  port: 8080\n  host: localhost\n")

	t.Setenv("TT_SERVER_HOST", "override-host")

	ctx := context.Background()

	cfg, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithoutSchema().
		Build(ctx)
	require.NoError(t, err)

	var host string

	_, err = cfg.Get(config.NewKeyPath("server/host"), &host)
	require.NoError(t, err)
	assert.Equal(t, "override-host", host)

	// File value should still be present for non-overridden keys.
	var port string

	_, err = cfg.Get(config.NewKeyPath("server/port"), &port)
	require.NoError(t, err)
	assert.Equal(t, "8080", port)
}

func TestBuild_DefaultEnvLowestPriority(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	writeFile(t, cfgPath, "server:\n  port: 8080\n")

	// Default env should NOT override the file value.
	t.Setenv("TT_SERVER_PORT_DEFAULT", "9999")
	// Default env for a missing key should appear.
	t.Setenv("TT_SERVER_HOST_DEFAULT", "default-host")

	ctx := context.Background()

	cfg, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithoutSchema().
		Build(ctx)
	require.NoError(t, err)

	// File value wins over default env.
	var port string

	_, err = cfg.Get(config.NewKeyPath("server/port"), &port)
	require.NoError(t, err)
	assert.Equal(t, "8080", port, "file should override default env")

	var host string

	_, err = cfg.Get(config.NewKeyPath("server/host"), &host)
	require.NoError(t, err)
	assert.Equal(t, "default-host", host, "default env should fill missing keys")
}

func TestBuild_FileOverridesStorage(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	writeFile(t, cfgPath, "server:\n  port: 8080\n  host: file-host\n")

	mock := testutil.NewMockStorage()
	testutil.PutIntegrity(mock, "/config/", "app",
		[]byte("server:\n  host: storage-host\n  region: storage-region\n"))

	typed := testutil.NewRawTyped(mock, "/config/")
	ctx := context.Background()

	cfg, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithStorage(typed).
		WithoutSchema().
		Build(ctx)
	require.NoError(t, err)

	var host string

	_, err = cfg.Get(config.NewKeyPath("server/host"), &host)
	require.NoError(t, err)
	assert.Equal(t, "file-host", host, "file should override storage")

	var region string

	_, err = cfg.Get(config.NewKeyPath("server/region"), &region)
	require.NoError(t, err)
	assert.Equal(t, "storage-region", region, "storage value should remain for non-overridden keys")
}

func TestBuild_EnvOverridesStorage(t *testing.T) {
	mock := testutil.NewMockStorage()
	testutil.PutIntegrity(mock, "/config/", "app",
		[]byte("server:\n  host: storage-host\n"))

	typed := testutil.NewRawTyped(mock, "/config/")

	t.Setenv("TT_SERVER_HOST", "env-host")

	ctx := context.Background()

	cfg, err := tarantool.New().
		WithStorage(typed).
		WithoutSchema().
		Build(ctx)
	require.NoError(t, err)

	var host string

	_, err = cfg.Get(config.NewKeyPath("server/host"), &host)
	require.NoError(t, err)
	assert.Equal(t, "env-host", host, "env should override storage")
}

const precedenceInstance = "groups/g/replicasets/r/instances/i"

// effectiveAny reads path of the effective config of the instance of cfg.
func effectiveAny(t *testing.T, cfg config.Config, path string) any {
	t.Helper()

	instance, err := cfg.Effective(config.NewKeyPath(precedenceInstance))
	require.NoError(t, err)

	var value any

	_, err = instance.Get(config.NewKeyPath(path), &value)
	require.NoError(t, err, path)

	return value
}

// TestBuild_SourcesOverScopes checks that the sources outrank the scopes, as
// Tarantool merges them: it makes the config of the instance of each source
// on its own, the scopes merged, and merges these by the priority of the
// sources. A global key of the file wins over an instance key of the
// storage, as an instance key of the file does over a global key of the
// storage, and the environment wins over both.
func TestBuild_SourcesOverScopes(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	writeFile(t, cfgPath, `labels:
  b: file-global
groups:
  g:
    replicasets:
      r:
        instances:
          i:
            labels:
              a: file-instance
`)

	mock := testutil.NewMockStorage()
	testutil.PutIntegrity(mock, "/config/", "all", []byte(`labels:
  a: storage-global
  k: storage-global
groups:
  g:
    replicasets:
      r:
        instances:
          i:
            labels:
              b: storage-instance
              d: storage-instance
            memtx:
              memory: storage-instance
`))

	t.Setenv("TT_MEMTX_MEMORY", "env-global")

	cfg, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithStorage(testutil.NewRawTyped(mock, "/config/")).
		WithoutSchema().
		Build(t.Context())
	require.NoError(t, err)

	assert.Equal(t, map[string]any{
		"a": "file-instance",
		"b": "file-global",
		"k": "storage-global",
		"d": "storage-instance",
	}, effectiveAny(t, cfg, "labels"))
	assert.Equal(t, "env-global", effectiveAny(t, cfg, "memtx/memory"))
}

// TestBuild_NullIsUnset checks that null is no value, as in Tarantool: the
// sources and the scopes under it fill it in.
func TestBuild_NullIsUnset(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
	writeFile(t, cfgPath, `memtx:
  memory: null
snapshot:
  count: file-global
groups:
  g:
    replicasets:
      r:
        instances:
          i:
            replication:
              failover: null
            snapshot:
              count: null
`)

	mock := testutil.NewMockStorage()
	testutil.PutIntegrity(mock, "/config/", "all", []byte("replication:\n  failover: manual\n"))

	t.Setenv("TT_MEMTX_MEMORY_DEFAULT", "env-default")

	cfg, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithStorage(testutil.NewRawTyped(mock, "/config/")).
		WithoutSchema().
		Build(t.Context())
	require.NoError(t, err)

	assert.Equal(t, "manual", effectiveAny(t, cfg, "replication/failover"),
		"null of the file over a value of the storage")
	assert.Equal(t, "env-default", effectiveAny(t, cfg, "memtx/memory"),
		"null of the file over a default of the environment")
	assert.Equal(t, "file-global", effectiveAny(t, cfg, "snapshot/count"),
		"null of the instance over the global scope")

	var memory any

	_, err = cfg.Get(config.NewKeyPath("memtx/memory"), &memory)
	require.NoError(t, err)
	assert.Equal(t, "env-default", memory, "null over a lower source in the merged config")
}

func TestBuild_FullStack(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	writeFile(t, cfgPath, "server:\n  port: 8080\n  host: file-host\n  mode: production\n")

	mock := testutil.NewMockStorage()
	testutil.PutIntegrity(mock, "/config/", "app",
		[]byte("server:\n  host: storage-host\n  timeout: 30\n"))

	typed := testutil.NewRawTyped(mock, "/config/")

	// Default env: lowest.
	t.Setenv("TT_SERVER_LOGLEVEL_DEFAULT", "info")
	// Regular env: highest.
	t.Setenv("TT_SERVER_HOST", "env-host")

	ctx := context.Background()

	cfg, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithStorage(typed).
		WithoutSchema().
		Build(ctx)
	require.NoError(t, err)

	// env-host wins (env > storage > file > default-env).
	var host string

	_, err = cfg.Get(config.NewKeyPath("server/host"), &host)
	require.NoError(t, err)
	assert.Equal(t, "env-host", host)

	// From file (not overridden).
	var port string

	_, err = cfg.Get(config.NewKeyPath("server/port"), &port)
	require.NoError(t, err)
	assert.Equal(t, "8080", port)

	// From storage (not overridden).
	var timeout string

	_, err = cfg.Get(config.NewKeyPath("server/timeout"), &timeout)
	require.NoError(t, err)
	assert.Equal(t, "30", timeout)

	// From default env.
	var loglevel string

	_, err = cfg.Get(config.NewKeyPath("server/loglevel"), &loglevel)
	require.NoError(t, err)
	assert.Equal(t, "info", loglevel)
}

func TestBuild_Inheritance(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	writeFile(t, cfgPath, `
replication:
  failover: manual
groups:
  storages:
    replicasets:
      s-001:
        leader: s-001-a
        instances:
          s-001-a:
            iproto:
              listen: 3301
`)

	ctx := context.Background()

	cfg, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithoutSchema().
		Build(ctx)
	require.NoError(t, err)

	instanceCfg, err := cfg.Effective(
		config.NewKeyPath("groups/storages/replicasets/s-001/instances/s-001-a"))
	require.NoError(t, err)

	// Inherited from global.
	var failover string

	_, err = instanceCfg.Get(config.NewKeyPath("replication/failover"), &failover)
	require.NoError(t, err)
	assert.Equal(t, "manual", failover)

	// leader should be inherited from replicaset level by default.
	var leader string

	_, err = instanceCfg.Get(config.NewKeyPath("leader"), &leader)
	require.NoError(t, err)
	assert.Equal(t, "s-001-a", leader)
}

func TestBuild_Inheritance_LeaderCanBeExcluded(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	writeFile(t, cfgPath, `
replication:
  failover: manual
groups:
  storages:
    replicasets:
      s-001:
        leader: s-001-a
        instances:
          s-001-a:
            iproto:
              listen: 3301
`)

	ctx := context.Background()

	cfg, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithoutSchema().
		WithInheritanceOption(config.WithNoInherit("leader")).
		Build(ctx)
	require.NoError(t, err)

	instanceCfg, err := cfg.Effective(
		config.NewKeyPath("groups/storages/replicasets/s-001/instances/s-001-a"))
	require.NoError(t, err)

	// leader should NOT be inherited when explicitly excluded.
	_, ok := instanceCfg.Lookup(config.NewKeyPath("leader"))
	assert.False(t, ok, "leader should not be inherited when excluded")
}

func TestBuild_InheritanceMergeDeep(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	writeFile(t, cfgPath, `
groups:
  storages:
    credentials:
      users:
        admin:
          password: admin123
    replicasets:
      s-001:
        credentials:
          users:
            monitor:
              password: monitor123
        instances:
          s-001-a:
            credentials:
              users:
                operator:
                  password: op123
`)

	ctx := context.Background()

	cfg, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithoutSchema().
		Build(ctx)
	require.NoError(t, err)

	instanceCfg, err := cfg.Effective(
		config.NewKeyPath("groups/storages/replicasets/s-001/instances/s-001-a"))
	require.NoError(t, err)

	// Credentials: MergeDeep — all users present from all levels.
	var adminPass string

	_, err = instanceCfg.Get(config.NewKeyPath("credentials/users/admin/password"), &adminPass)
	require.NoError(t, err)
	assert.Equal(t, "admin123", adminPass)

	var monitorPass string

	_, err = instanceCfg.Get(config.NewKeyPath("credentials/users/monitor/password"), &monitorPass)
	require.NoError(t, err)
	assert.Equal(t, "monitor123", monitorPass)

	var opPass string

	_, err = instanceCfg.Get(config.NewKeyPath("credentials/users/operator/password"), &opPass)
	require.NoError(t, err)
	assert.Equal(t, "op123", opPass)
}

func TestBuild_CustomInheritanceOption(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	// Use maps (not arrays) so MergeDeep works with YAML-sourced data.
	writeFile(t, cfgPath, `
groups:
  storages:
    labels:
      env: production
    replicasets:
      s-001:
        labels:
          region: us-east
        instances:
          s-001-a: {}
`)

	ctx := context.Background()

	cfg, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithoutSchema().
		WithInheritanceOption(
			config.WithInheritMerge("labels", config.MergeDeep),
		).
		Build(ctx)
	require.NoError(t, err)

	instanceCfg, err := cfg.Effective(
		config.NewKeyPath("groups/storages/replicasets/s-001/instances/s-001-a"))
	require.NoError(t, err)

	var env string

	_, err = instanceCfg.Get(config.NewKeyPath("labels/env"), &env)
	require.NoError(t, err)
	assert.Equal(t, "production", env)

	var region string

	_, err = instanceCfg.Get(config.NewKeyPath("labels/region"), &region)
	require.NoError(t, err)
	assert.Equal(t, "us-east", region)
}

func TestBuild_WithSchema(t *testing.T) {
	t.Parallel()

	// YAML parser stores all scalars as strings, so schema must accept strings.
	schema := []byte(`{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type": "object",
		"properties": {
			"server": {
				"type": "object",
				"properties": {
					"host": { "type": "string" },
					"port": { "type": "integer" }
				}
			}
		},
		"additionalProperties": false
	}`)

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	writeFile(t, cfgPath, "server:\n  host: localhost\n  port: 8080\n")

	ctx := context.Background()

	// Use an isolated env prefix to prevent TT_CLI_* env vars from leaking
	// into the config and failing additionalProperties validation.
	cfg, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithSchema(schema).
		WithEnvPrefix("TT_TESTONLY_").
		Build(ctx)
	require.NoError(t, err)

	var host string

	_, err = cfg.Get(config.NewKeyPath("server/host"), &host)
	require.NoError(t, err)
	assert.Equal(t, "localhost", host)
}

func TestBuild_WithSchemaValidationError(t *testing.T) {
	t.Parallel()

	schema := []byte(`{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type": "object",
		"properties": {
			"server": {
				"type": "object",
				"properties": {
					"port": { "type": "string" }
				}
			}
		},
		"additionalProperties": false
	}`)

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	// YAML stores 80 as int64, schema expects string → validation fails.
	writeFile(t, cfgPath, "server:\n  port: 80\n")

	ctx := context.Background()

	_, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithSchema(schema).
		Build(ctx)
	require.Error(t, err)
}

func TestBuild_WithSchemaFile(t *testing.T) {
	t.Parallel()

	schema := `{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type": "object",
		"properties": {
			"port": { "type": "integer" }
		},
		"additionalProperties": false
	}`

	dir := t.TempDir()
	schemaPath := filepath.Join(dir, "schema.json")
	writeFile(t, schemaPath, schema)

	cfgPath := filepath.Join(dir, "config.yaml")
	writeFile(t, cfgPath, "port: 8080\n")

	ctx := context.Background()

	// Use an isolated env prefix to prevent TT_CLI_* env vars from leaking
	// into the config and failing additionalProperties validation.
	cfg, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithSchemaFile(schemaPath).
		WithEnvPrefix("TT_TESTONLY_").
		Build(ctx)
	require.NoError(t, err)

	var port int64

	_, err = cfg.Get(config.NewKeyPath("port"), &port)
	require.NoError(t, err)
	assert.Equal(t, int64(8080), port)
}

func TestBuild_WithSchemaFile_NotFound(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	writeFile(t, cfgPath, "port: 8080\n")

	ctx := context.Background()

	_, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithSchemaFile("/nonexistent/schema.json").
		Build(ctx)
	require.ErrorIs(t, err, tarantool.ErrSchemaRead)
}

func TestBuild_WithoutSchema(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	writeFile(t, cfgPath, "anything:\n  goes: true\n")

	ctx := context.Background()

	cfg, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithoutSchema().
		Build(ctx)
	require.NoError(t, err)

	var goes string

	_, err = cfg.Get(config.NewKeyPath("anything/goes"), &goes)
	require.NoError(t, err)
	assert.Equal(t, "true", goes)
}

func TestBuild_CustomEnvPrefix(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	writeFile(t, cfgPath, "server:\n  port: 8080\n")

	t.Setenv("MYAPP_SERVER_HOST", "custom-host")

	ctx := context.Background()

	cfg, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithEnvPrefix("MYAPP_").
		WithoutSchema().
		Build(ctx)
	require.NoError(t, err)

	var host string

	_, err = cfg.Get(config.NewKeyPath("server/host"), &host)
	require.NoError(t, err)
	assert.Equal(t, "custom-host", host)
}

func TestBuild_BuildMutable(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	writeFile(t, cfgPath, "server:\n  port: 8080\n")

	ctx := context.Background()

	cfg, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithoutSchema().
		BuildMutable(ctx)
	require.NoError(t, err)
	require.NotNil(t, cfg)

	var port string

	_, err = cfg.Get(config.NewKeyPath("server/port"), &port)
	require.NoError(t, err)
	assert.Equal(t, "8080", port)
}

func TestBuild_EmptyBuilder(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	_, err := tarantool.New().
		WithoutSchema().
		Build(ctx)
	require.NoError(t, err)
}

func TestBuild_MutuallyExclusive_BuildMutable(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	_, err := tarantool.New().
		WithConfigFile("/some/file.yaml").
		WithConfigDir("/some/dir").
		WithoutSchema().
		BuildMutable(ctx)
	require.ErrorIs(t, err, tarantool.ErrMutuallyExclusive)
}

func TestDefaultEnvTransform_SkipsNonDefault(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	writeFile(t, cfgPath, "server:\n  port: 8080\n")

	t.Setenv("TT_SERVER_PORT", "9999")

	ctx := context.Background()

	cfg, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithoutSchema().
		Build(ctx)
	require.NoError(t, err)

	// The regular env (highest priority) overrides the file.
	var port string

	_, err = cfg.Get(config.NewKeyPath("server/port"), &port)
	require.NoError(t, err)
	assert.Equal(t, "9999", port)
}

func TestBuild_ConflictMatrix(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	writeFile(t, cfgPath, "key: value\n")

	anySchema := []byte(`{"type":"object"}`)
	anySchemaFile := "/nonexistent/schema.json"

	cases := []struct {
		name    string
		builder *tarantool.Builder
	}{
		{
			name: "WithSchema+WithSchemaFile",
			builder: tarantool.New().
				WithConfigFile(cfgPath).
				WithSchema(anySchema).
				WithSchemaFile(anySchemaFile),
		},
		{
			name: "WithSchema+WithSchemaVersion",
			builder: tarantool.New().
				WithConfigFile(cfgPath).
				WithSchema(anySchema).
				WithSchemaVersion("3.7.0"),
		},
		{
			name: "WithSchema+WithoutSchema",
			builder: tarantool.New().
				WithConfigFile(cfgPath).
				WithSchema(anySchema).
				WithoutSchema(),
		},
		{
			name: "WithSchema+WithSchemaURLDefault",
			builder: tarantool.New().
				WithConfigFile(cfgPath).
				WithSchema(anySchema).
				WithSchemaURLDefault(),
		},
		{
			name: "WithSchema+WithSchemaURL",
			builder: tarantool.New().
				WithConfigFile(cfgPath).
				WithSchema(anySchema).
				WithSchemaURL("https://example.com/schema.json"),
		},
		{
			name: "WithSchemaFile+WithSchemaVersion",
			builder: tarantool.New().
				WithConfigFile(cfgPath).
				WithSchemaFile(anySchemaFile).
				WithSchemaVersion("3.7.0"),
		},
		{
			name: "WithSchemaFile+WithoutSchema",
			builder: tarantool.New().
				WithConfigFile(cfgPath).
				WithSchemaFile(anySchemaFile).
				WithoutSchema(),
		},
		{
			name: "WithSchemaFile+WithSchemaURLDefault",
			builder: tarantool.New().
				WithConfigFile(cfgPath).
				WithSchemaFile(anySchemaFile).
				WithSchemaURLDefault(),
		},
		{
			name: "WithSchemaFile+WithSchemaURL",
			builder: tarantool.New().
				WithConfigFile(cfgPath).
				WithSchemaFile(anySchemaFile).
				WithSchemaURL("https://example.com/schema.json"),
		},
		{
			name: "WithSchemaVersion+WithoutSchema",
			builder: tarantool.New().
				WithConfigFile(cfgPath).
				WithSchemaVersion("3.7.0").
				WithoutSchema(),
		},
		{
			name: "WithSchemaVersion+WithSchemaURLDefault",
			builder: tarantool.New().
				WithConfigFile(cfgPath).
				WithSchemaVersion("3.7.0").
				WithSchemaURLDefault(),
		},
		{
			name: "WithSchemaVersion+WithSchemaURL",
			builder: tarantool.New().
				WithConfigFile(cfgPath).
				WithSchemaVersion("3.7.0").
				WithSchemaURL("https://example.com/schema.json"),
		},
		{
			name: "WithoutSchema+WithSchemaURLDefault",
			builder: tarantool.New().
				WithConfigFile(cfgPath).
				WithoutSchema().
				WithSchemaURLDefault(),
		},
		{
			name: "WithoutSchema+WithSchemaURL",
			builder: tarantool.New().
				WithConfigFile(cfgPath).
				WithoutSchema().
				WithSchemaURL("https://example.com/schema.json"),
		},
		{
			name: "WithSchemaURLDefault+WithSchemaURL",
			builder: tarantool.New().
				WithConfigFile(cfgPath).
				WithSchemaURLDefault().
				WithSchemaURL("https://example.com/schema.json"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, err := tc.builder.Build(ctx)
			require.Error(t, err)
			assert.ErrorIsf(t, err, tarantool.ErrConflictingSchemaOptions,
				"expected ErrConflictingSchemaOptions, got: %v", err)
		})
	}
}

// Uses a user-registered minimal schema to avoid coupling to real Tarantool
// schema content.
func TestBuild_WithSchemaVersion_Hit(t *testing.T) {
	t.Parallel()

	const ver = "99.10.0"

	minSchema := []byte(`{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type": "object",
		"properties": {
			"key": { "type": "string" }
		},
		"additionalProperties": false
	}`)

	err := tarantool.RegisterSchema(ver, minSchema)
	require.NoError(t, err)

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	writeFile(t, cfgPath, "key: value\n")

	ctx := context.Background()

	cfg, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithSchemaVersion(ver).
		WithEnvPrefix("TT_TESTONLY_").
		Build(ctx)
	require.NoError(t, err)

	var val string

	_, err = cfg.Get(config.NewKeyPath("key"), &val)
	require.NoError(t, err)
	assert.Equal(t, "value", val)
}

func TestBuild_WithSchemaVersion_Miss(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.yaml")
	writeFile(t, cfgPath, "key: value\n")

	ctx := context.Background()

	_, err := tarantool.New().
		WithConfigFile(cfgPath).
		WithSchemaVersion("99.99.99").
		Build(ctx)
	require.Error(t, err)
	assert.ErrorIsf(t, err, tarantool.ErrUnknownSchemaVersion,
		"expected ErrUnknownSchemaVersion, got: %v", err)
}

// writeFile is a test helper that writes content to a file.
func writeFile(t *testing.T, path, content string) {
	t.Helper()

	err := os.WriteFile(path, []byte(content), 0o600)
	require.NoError(t, err)
}
