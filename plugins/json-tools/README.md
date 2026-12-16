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
`github.com/vilox-io/vilox v0.4.0`. The published catalog package includes the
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

```sh
vilox plugin install --source "$PWD"
vilox plugin invoke --json '{"pluginId":"json-tools","action":"json.merge","input":{"document":{"a":1},"patch":{"b":2}}}'
```

The installed package contains `plugin.json` and the compiled `json-tools`
binary. No binary is committed to this repository.
