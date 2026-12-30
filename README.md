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

Select the target workspace. To see the three cases, register the logical app
`lab` under **Settings → Workspace & apps** (设置 → 工作区与应用). Use
`dev.vilox.lab` for each Lab platform target. With only the package name,
this source lists the plugin and resource but hides the cases.

In Studio, open **Plugins** (插件) in the sidebar, then **Sources → Connect
Vilox Community** (来源 → 接入 Vilox 社区). This adds or refreshes one read-only
`vilox-community` source. Browsing and installing need no default publishing
target. Connecting preserves any existing target. Install entries separately
in the selected workspace.

- Preview and install a case with its dependencies in **Cases → Discover**
  (用例 → 发现) or the **Case packages** (用例包) tab on the Extensions page.
- Install **JSON Tools** in **Plugins → Plugin marketplace** (插件 → 插件市场).
  Vilox builds it from source and enables it in this workspace.
- Inspect or mount `sample-users` independently in **Resources** (资源).

### CLI

Find `WORKSPACE_ID` with `vilox workspace list`. Check existing sources first.
Reuse a matching source. If the ID points elsewhere, resolve the conflict
before using `source add`, which can replace an existing configuration.

```sh
vilox --workspace WORKSPACE_ID catalog sources
```

For a new source, preview with `catalog source preview` using the same flags
as the add command below. Expect one plugin, three case packages and one
resource. For a local Git repository, pass its absolute path and a committed ref.

```sh
vilox --workspace WORKSPACE_ID catalog source add \
  --source-id vilox-community \
  --kind repository \
  --repository https://github.com/vilox-io/vilox-community.git \
  --ref main \
  --name "Vilox Community"
vilox --workspace WORKSPACE_ID catalog sources
vilox --workspace WORKSPACE_ID catalog list --source-id vilox-community
```

In `catalog sources`, `error` indicates an unavailable source. Each item in
`problems` identifies a faulty entry by path. Other valid entries remain
available. Filter `catalog list` with `--kind plugin`, `--kind case` or
`--kind resource`.

Replace `REVISION` with the **entry** revision of `lab-dataset-login` from
`catalog list`.

```sh
vilox --workspace WORKSPACE_ID catalog plan \
  --items '[{"entry":{"sourceId":"vilox-community","kind":"case","entryId":"lab-dataset-login","revision":"REVISION"},"action":"install"}]' \
  --bindings '[]'
```

Review the expanded items, revisions, bindings and conflicts. Save the entire
returned plan as the value of the `plan` field in `apply.json`, then run
`vilox --workspace WORKSPACE_ID catalog apply --json @apply.json`.
For a local plugin build, install the `package` directory returned by
[`vilox plugin build`](plugins/json-tools/README.md#install-in-vilox).

Removing the source stops synchronization and keeps installed entries.
Remove dependent cases before unmounting a shared resource. Removing a case
leaves its resource mounted. Removing a plugin clears the current workspace's
selection. Other workspaces retain their selections.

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

Unknown fields are rejected. For catalog entries with `go.mod`, Vilox builds
the plugin at install time with the local Go toolchain. Include
`vendor/modules.txt` and a `vendor/` tree when it has module requirements.
Run `go mod vendor` after changing the SDK version. Keep the generated SDK
types and license files in the vendor tree. Do not commit the compiled binary.

See `plugins/json-tools/README.md` for a runnable action example.

### Host-specific providers

The 0.7 catalog pins each host ZIP by SHA-256 in `artifacts`. The current
[OpenCV](https://github.com/vilox-io/vilox-plugin-opencv) and
[PaddleOCR](https://github.com/vilox-io/vilox-plugin-paddleocr) entries pin
local development builds. The linked repositories contain source and build instructions. For direct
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
| `dependencies` | Resource dependencies use `{kind: "resource", id, policy, as?}`. The input name defaults to `id`. The policy is `fixed`, `track-branch`, or `follow-build`. |

Same-repository dependencies are resolved against the selected snapshot of the
case's own source. The Engine records the source identity and exact revision in
the plan and run binding, so authors do not hand-copy revisions into
`case.json`. Omit `as` to read by resource ID, for example
`context.data.json('sample-users', 'content.json')`. When supplying an explicit
alias, use an identifier such as `sampleUsers` and read the same name.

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
`ctx.data.bytes/text/csv/json`. A `policy: "fixed"` binding locks the content
used for the run. The directory name must equal the asset `id`.

## Versioning

- Plugin and resource versions are semver. Bump `version` for every published
  behavior or content change.
- A case has no version field; its catalog revision is the content digest of
  `case.json` plus every listed file. Any edit produces a new revision.
- Published revisions are immutable. Do not rewrite history or silently change
  content under the same version.
- Same-repository dependencies resolve from the selected source snapshot.
  For resources, declare `kind`, `id`, `policy` and optionally `as`. The Engine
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
   - `vilox --workspace WORKSPACE_ID catalog sources` shows no problems for the source;
   - exclude binaries, secrets, internal URLs, customer data and generated
     files outside required vendored dependencies.
4. Open a pull request against `main` with the entry ID, the behavior it adds,
   and the exact commands you ran. State what was verified and what was not.

Case style: use semantic locators (`getByTestId`, `getByRole`, `getByText`),
never fixed sleeps. Wait on UI, network, or backend state. Assertions should
describe one obligation each.

## Running the sample cases

Install Vilox Lab from its [independent release](https://github.com/vilox-io/vilox-lab/releases).
All three samples use local UI state and run without the Lab backend.
After installation, open **Cases → My cases** (用例 → 我的用例).

- `lab-login-unicode` fills the nickname with `小明 👩‍💻 cafe\u0301`, where
  the last two code points are `e` and U+0301. It checks the echo,
  `Length: 14` (UTF-16 code units) and the exact input value.
- `lab-overlay-dialog` opens the dialog, checks for **确认删除？**, taps
  **确定** and expects `Dialog: confirmed`.

The dataset sample declares its same-repository resource dependency in
`cases/lab-dataset-login/case.json`:

```json
{
  "kind": "resource",
  "id": "sample-users",
  "policy": "fixed"
}
```

The install plan binds `sample-users` from the same source snapshot under its
ID, or reuses a compatible existing binding. The case reads
it through `context.data.json('sample-users', 'content.json')`, where
`content.json` is materialized from the inline asset.

## License

MIT Non-Commercial License, free for non-commercial use only. Commercial
use requires a separate written license from the copyright holder. See
[LICENSE](LICENSE).

## 中文说明

在目标工作区的「设置 → 工作区与应用」登记逻辑应用 `lab`，各端包名为
`dev.vilox.lab`。仅填写包名时，列表只显示插件和资源。点击侧栏「插件」，
在「来源」中选择「接入 Vilox 社区」。重复接入会复用并刷新同一个只读源。
浏览和安装无需设置默认发布目标，接入会保留已有目标。

- 「插件 → 插件市场」安装 JSON Tools 时从源码离线编译，安装成功后在当前
  工作区启用。本地安装请使用 `vilox plugin build` 输出的 `package` 路径。
- 「用例 → 发现」可预览三个用例包及其依赖。安装 `lab-dataset-login` 会
  按固定修订挂载同源的 `sample-users` 或复用已有兼容绑定。
- 「资源」可查看或单独挂载数据集。`ctx.data.json('sample-users', 'content.json')`
  默认按资源 ID 读取。另取别名时，`as` 和读取参数都用 `sampleUsers`。

删除来源会停止同步并保留已安装条目。移除依赖数据集的用例后，可在「资源」
单独解除挂载。移除插件只清除当前工作区的选用记录。

目录名必须与清单里的 `id` 一致。新增条目时一次 PR 只放一个条目，先跑
JSON 校验、插件编译和目录源扫描，再提交。移植到自己的 App 时，请替换
`app.id` 和定位器。
