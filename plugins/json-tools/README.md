# JSON Tools

`json-tools` is a small, deterministic Go plugin for two authoring tasks:

- `json.merge` applies an [RFC 7386](https://www.rfc-editor.org/rfc/rfc7386) JSON Merge Patch.
- `json.diff` compares two JSON values and reports each difference as an
  [RFC 6901](https://www.rfc-editor.org/rfc/rfc6901) JSON Pointer.

Both actions are read-only: they transform input and never touch a device,
the network, or workspace state.

## Build

The plugin requires Go 1.26 or newer and consumes the Vilox Go plugin SDK
(`github.com/vilox-io/vilox/sdk/plugin`) through the root module
`github.com/vilox-io/vilox v0.4.1`. The published catalog package includes the
matching `vendor/` tree because the Vilox plugin builder runs
`go build -mod=vendor`.

```sh
go build -mod=vendor -o /tmp/json-tools .
```

## Try it

```sh
printf '%s' '{"document":{"name":"old","tags":["a"],"nested":{"keep":1,"drop":2}},"patch":{"name":"new","tags":["b"],"nested":{"drop":null,"add":3}}}' \
  | /tmp/json-tools merge-patch
```

```json
{"result":{"name":"new","nested":{"add":3,"keep":1},"tags":["b"]}}
```

```sh
printf '%s' '{"left":{"a":1,"b":[true,null]},"right":{"a":1,"b":[true,false],"c":"x"}}' \
  | /tmp/json-tools diff
```

```json
{"differences":[{"path":"/b/1","left":null,"right":false},{"path":"/c","left":null,"right":"x","leftMissing":true}],"equal":false}
```

## Install in Vilox

Run the local author commands from this plugin directory. They validate and
build the source package without starting the Engine. The build prints JSON
whose `package` field is the installable directory containing `plugin.json`
and the compiled executable.

```sh
vilox plugin check .
vilox plugin build .
```

Plugin installation, enablement, settings, and invocation are scoped to a
workspace. Find the target workspace ID with `vilox workspace list`, then pass
`--workspace WORKSPACE_ID` (or export `VILOX_WORKSPACE=WORKSPACE_ID`). Replace
`/absolute/path/from/the/package/field` with the `package` path printed by
`vilox plugin build`.

```sh
vilox --workspace WORKSPACE_ID plugin install \
  --source /absolute/path/from/the/package/field
vilox --workspace WORKSPACE_ID plugin list
vilox --workspace WORKSPACE_ID plugin invoke --json '{"pluginId":"json-tools","action":"json.merge","input":{"document":{"a":1},"patch":{"b":2}}}'
vilox --workspace WORKSPACE_ID plugin invoke --json '{"pluginId":"json-tools","action":"json.diff","input":{"left":{"a":1},"right":{"a":1,"b":2}}}'
```

Installation selects and enables the plugin in this workspace. The same
immutable package files can serve several workspaces. Removing the plugin
from one workspace clears its selection and preserves the others.

Alternatively, [connect the community source](../../README.md#use-this-repository-as-a-catalog-source)
in Studio, then choose **Plugins → Plugin marketplace** (插件 → 插件市场)
and install **JSON Tools**. Vilox builds the source locally during installation.
Removing the source stops synchronization and keeps the installed plugin.

After installation, open **Plugins → Installed** (插件 → 已安装).
Choose **Apply JSON Merge
Patch** or **Diff JSON Values** to open that action page. The `json` editors
accept JSON values for the manifest's required fields (`Document` and `Patch`,
or `Left` and `Right`) and call the same `json.merge` and `json.diff` actions
used by `plugin invoke`. The submit buttons use the manifest's **Apply patch**
and **Compare** labels, and results render as structured JSON. Each action
page can be pinned to the sidebar, with pin state stored per browser and
workspace.

`plugin.json` (version `1.2.2`) declares the `merge-patch` and `diff` commands,
maps `json.merge` to `merge-patch` and `json.diff` to `diff`, and defines
`placements: ["page"]`, the field controls, and the submit labels. `main.go`
registers the matching `merge-patch` and `diff` handlers. These action `ui`
blocks supply the complete Studio interface.

No binary is committed to this repository.
