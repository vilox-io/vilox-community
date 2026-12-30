# Vilox Community

Community-maintained plugins, test cases, and resources for
[Vilox](https://github.com/vilox-io/vilox). This repository is a catalog source:
point a Vilox workspace at it and the entries appear in the plugin, case, and
resource markets.

The repository is intentionally small and inspectable. Every entry is plain
source; no compiled binaries or published artifacts are committed.

## What is inside

| Entry | Kind | What it demonstrates |
| --- | --- | --- |
| `plugins/vilox-paddleocr` | plugin | Darwin arm64 CPU text recognition with model-backed word boxes for vision.ocr v1. |
| `plugins/vilox-opencv` | plugin | Offline Darwin arm64 host archive for the vision.template v1 provider. |
| `plugins/json-tools` | plugin | A real Go CLI plugin with two actions, JSON Schemas on both sides, and an offline vendored build. |
| `cases/lab-login-unicode` | case | Text input and exact readback with CJK, emoji, and combining characters. |
| `cases/lab-overlay-dialog` | case | Semantic locators and a dialog interaction on the Vilox Lab fixture. |
| `cases/lab-dataset-login` | case | A same-repository `dataset` resource read through `ctx.data.json`. |
| `assets/sample-users` | resource | An inline `dataset` resource used by `lab-dataset-login`. |

The three cases target `lab`, the logical application ID for the open-source
[Vilox Lab](https://github.com/vilox-io/vilox-lab) fixture. They are reference cases: copy them, change
`app.id` and the locators, and use the same structure for your own app.

## Repository layout

```text
plugins/<entry-id>/
  plugin.json
  ...plugin source...
cases/<entry-id>/
  case.json
  ...case files...
assets/<entry-id>/
  asset.json
  ...optional supporting files...
```

The repository scanner treats every non-hidden subdirectory of `plugins/`,
`cases/`, and `assets/` as one entry of the corresponding kind. A single
`kind: repository` source scans all three directories; a missing directory
simply has no entries of that kind. The directory name must equal the `id` in
the manifest.

## Use this repository as a catalog source

Add the repository once with `kind: repository`:

```sh
vilox catalog source add \
  --source-id vilox-community \
  --kind repository \
  --repository https://github.com/vilox-io/vilox-community.git \
  --ref main \
  --name "Vilox Community"
```

For a local checkout, use its absolute path as `--repository`. Then browse with
`vilox catalog list --source-id vilox-community`, optionally filtering with
`--kind plugin`, `--kind case`, or `--kind resource`. `vilox catalog sources`
reports scanner problems per entry.

Before the case market can browse or install this repository, bind the
workspace to the same repository source:

```sh
vilox catalog case-source set --source-id vilox-community
```

Use the Install action in Studio's plugin/resource market, or pass the exact
catalog revision to `catalog.plan` and `catalog.apply`. A plugin can also be
installed directly from a checkout with `vilox plugin install --source
/absolute/path/to/plugins/json-tools`; the installed plugin must then be
selected in the workspace before a case can call it.

The `lab-dataset-login` case declares its `sample-users` resource dependency
relative to this repository. The Engine resolves that dependency from the same
selected source snapshot and records the exact revision when planning and
applying the installation.

## Manifest contracts

### `plugin.json`

Required top-level fields: `schemaVersion` (`2`), `id`, `name`, `version`,
`kind`, and `description`. The only supported `kind` today is `cli`.

| Field | Contract |
| --- | --- |
| `id` | Lowercase identifier: `^[a-z][a-z0-9]*(?:[.-][a-z0-9]+)*$`. Must equal the directory name. |
| `version` | Semver `x.y.z`, optionally with a prerelease suffix. |
| `command` | Command namespace; identifier without dots. |
| `entrypoint` | Relative path to the executable inside the package. |
| `commands` | Declared command names. Every action, decoder, migration, and context command must reference one. |
| `actions` | Machine-readable actions: `id` (dotted), `name`, `effect` (`read`/`write`/`execute`/`admin`), `command`, `input` and `output` JSON Schemas. |

Unknown fields are rejected. A plugin whose package contains `go.mod` is built
at install time with the local Go toolchain; the package must contain
`vendor/modules.txt` and a `vendor/` tree when it has dependencies. Go
stdlib-only plugins still need a `vendor/modules.txt` for the Vilox plugin
builder. Do not commit the compiled binary.

See `plugins/json-tools/README.md` for a runnable action example.

### Host-specific providers

The 0.7 catalog pins each host ZIP by SHA-256 in `artifacts`. The current
OpenCV and PaddleOCR entries are local development builds. For direct
installation use the OpenCV ZIP or the PaddleOCR `-offline.zip` in Studio's
local installer, then select the capability in the workspace plugin detail.
For a disconnected catalog, pre-stage the host ZIP and any runtime and model
ZIPs by their individual SHA-256 under `plugins/.artifacts/<sha256>.zip`
in the Engine state directory.

For distribution, generate this manifest from the independently built plugin with `sdk/plugin/python/package.py --url` and the verified HTTPS archive location. Publish only the manifest in this catalog. A replacement archive requires a new immutable version. Model-bearing providers also pin the model digest and declare word-box support only after testing it.

### `case.json`

Required fields: `schemaVersion` (`1`), `id`, `app`, `entries`, `dependencies`,
and `files`.

| Field | Contract |
| --- | --- |
| `id` | Stable ID: `^[a-z0-9][a-z0-9._-]*$`. Must equal the directory name. |
| `app` | `{id, name?, platforms}` where platforms are a non-empty subset of `android`, `ios`, `harmony`. |
| `entries` | One or more `.vilox.ts` paths. Each must also appear in `files` as kind `case`. |
| `files` | `{path, target, kind}` entries. `kind` is `case`, `helper`, `data`, `baseline`, or `mock`. Targets must stay inside `cases/<id>/`. |
| `dependencies` | Same-repository requirements. Resource dependencies use `{kind: "resource", id, as, policy}`, where `id` names an entry in this repository, `as` is the `ctx.data.*` input name, and `policy` is `fixed`, `track-branch`, or `follow-build`. |

Same-repository dependencies are resolved against the selected snapshot of the
case's own source. The Engine records the source identity and exact revision in
the plan and run binding, so authors do not hand-copy revisions into
`case.json`. Resource dependencies are exposed to the case as `ctx.data.*`;
the binding input name is `as` and must match the first argument, for example
`context.data.json('sample-users', 'content.json')` pairs with
`as: "sample-users"`.

### `asset.json`

Required fields: `id`, `kind`, `name`, `description`, and `version`.

Supported `kind` values: `protocol`, `code`, `knowledge`,
`protobuf-descriptor-set`, `mock-rules`, and `dataset`.

Exactly one of these content forms is required:

- inline `content` (a JSON object, array, or string), which is fixed by
  definition, or
- `repository` plus `defaultVersionPolicy` (`fixed`, `track-branch`, or
  `follow-build`).

Inline content materializes as `content.json` (objects and arrays) or
`content.txt` (strings). A `dataset` resource is read by cases through
`ctx.data.bytes/text/csv/json`; the case's `as` value selects the input name
and its `policy: "fixed"` binding locks the content used for the run. The
directory name must equal the asset `id`.

## Versioning

- Plugin and resource versions are semver. Bump `version` for every published
  behavior or content change.
- A case has no version field; its catalog revision is the content digest of
  `case.json` plus every listed file. Any edit produces a new revision.
- Published revisions are immutable. Do not rewrite history or silently change
  content under the same version.
- Same-repository dependencies resolve from the selected source snapshot.
  Authors declare `kind`, `id`, `as`, and `policy`; the Engine records and
  locks the exact revisions when planning and applying the installation.

## Contributing

1. Fork `vilox-io/vilox-community` and create a branch such as
   `feat/my-plugin`.
2. Add exactly one entry per pull request. Keep the directory name equal to the
   manifest ID.
3. Verify before opening the pull request:
   - `python3 -m json.tool` accepts every JSON manifest;
   - a Go plugin builds with `go build -mod=vendor ./...`;
   - case manifests load with the Vilox catalog scanner and the TypeScript
     author API type-checks;
   - `vilox catalog sources` shows no problems for the source;
   - no binary, secret, internal URL, customer data, or generated file is
     included.
4. Open a pull request against `main` with the entry ID, the behavior it adds,
   and the exact commands you ran. State what was verified and what was not.

Case style: use semantic locators (`getByTestId`, `getByRole`, `getByText`),
never fixed sleeps. Wait on UI, network, or backend state. Assertions should
describe one obligation each.

## Running the sample cases

Install Vilox Lab from its [independent release](https://github.com/vilox-io/vilox-lab/releases).
Register it with logical ID `lab` and platform package IDs `dev.vilox.lab`. The login and overlay samples do not need the Lab backend;
they exercise local UI state.

The dataset sample declares its same-repository resource dependency in
`cases/lab-dataset-login/case.json`:

```json
{
  "kind": "resource",
  "id": "sample-users",
  "as": "sample-users",
  "policy": "fixed"
}
```

Installing the case through the `vilox-community` source plans and mounts
`sample-users` automatically with the input name `sample-users`. The case reads
it through `context.data.json('sample-users', 'content.json')`, where
`content.json` is materialized from the inline asset. Keep `as` aligned with
the first argument when copying or renaming the sample.

## License

MIT Non-Commercial License, free for non-commercial use only. Commercial
use requires a separate written license from the copyright holder. See
[LICENSE](LICENSE).

## 中文说明

本仓是 Vilox 的社区生态仓，用一个 `kind: repository` 目录源同时提供三类条目：

- `plugins/<id>/`：`plugin.json` 加源码；插件在安装时本机编译，不提交二进制。
- `cases/<id>/`：`case.json` 加 `.vilox.ts` 用例；同仓依赖用
  `kind`/`id`/`as`/`policy` 声明，由 Engine 从选定快照解析并锁定 revision。
- `assets/<id>/`：`asset.json`；inline `dataset` 固定策略，用例通过
  `ctx.data` 按 `as` 输入名读取。

目录名必须与 manifest 里的 `id` 一致。新增条目时一次 PR 只放一个条目，先跑
JSON 校验、插件编译和目录源扫描，再提交。示例用例针对开源 Vilox Lab
（逻辑标识 `lab`，平台包名 `dev.vilox.lab`），复制后把 `app.id` 和定位器换成自己的 App 即可。
