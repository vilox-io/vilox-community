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
| `plugins/json-tools` | plugin | A real Go CLI plugin with two actions, JSON Schemas on both sides, and an offline vendored build. |
| `cases/lab-login-unicode` | case | Text input and exact readback with CJK, emoji, and combining characters. |
| `cases/lab-overlay-dialog` | case | Semantic locators and a dialog interaction on the Vilox Lab fixture. |
| `cases/lab-dataset-login` | case | A version-pinned `dataset` resource read through `ctx.data.json`. |
| `assets/sample-users` | resource | An inline `dataset` resource used by `lab-dataset-login`. |

The three cases target `dev.vilox.lab`, the open-source acceptance fixture in
the main Vilox repository. They are reference cases: copy them, change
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

The catalog scanner treats every non-hidden subdirectory of the configured
directory as one entry. The default directories are `plugins`, `cases`, and
`assets`. The directory name must equal the `id` in the manifest.

## Use this repository as a catalog source

A catalog source has exactly one `kind`. Add the three kinds separately:

```sh
vilox catalog source add \
  --source-id vilox-community-plugins \
  --kind plugin \
  --repository https://github.com/vilox-io/vilox-community.git \
  --ref main \
  --name "Vilox Community Plugins"

vilox catalog source add \
  --source-id vilox-community-cases \
  --kind case \
  --repository https://github.com/vilox-io/vilox-community.git \
  --ref main \
  --name "Vilox Community Cases"

vilox catalog source add \
  --source-id vilox-community-assets \
  --kind resource \
  --repository https://github.com/vilox-io/vilox-community.git \
  --ref main \
  --name "Vilox Community Assets"
```

For a local checkout, use its absolute path as `--repository`. Then browse with
`vilox catalog list --kind plugin`, `--kind case`, or `--kind resource`.
`vilox catalog sources` reports scanner problems per entry.

Before the case market can browse or install this repository, bind the
workspace to the case source:

```sh
vilox catalog case-source set --source-id vilox-community-cases
```

Use the Install action in Studio's plugin/resource market, or pass the exact
catalog revision to `catalog.plan` and `catalog.apply`. A plugin can also be
installed directly from a checkout with `vilox plugin install --source
/absolute/path/to/plugins/json-tools`; the installed plugin must then be
selected in the workspace before a case can call it.

The `lab-dataset-login` case pins `sourceId: vilox-community-assets` because a
case dependency is an exact catalog reference. If you re-host the assets under
a different source ID, update that dependency in `case.json`.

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

### `case.json`

Required fields: `schemaVersion` (`1`), `id`, `app`, `entries`, `dependencies`,
and `files`.

| Field | Contract |
| --- | --- |
| `id` | Stable ID: `^[a-z0-9][a-z0-9._-]*$`. Must equal the directory name. |
| `app` | `{id, name?, platforms}` where platforms are a non-empty subset of `android`, `ios`, `harmony`. |
| `entries` | One or more `.vilox.ts` paths. Each must also appear in `files` as kind `case`. |
| `files` | `{path, target, kind}` entries. `kind` is `case`, `helper`, `data`, `baseline`, or `mock`. Targets must stay inside `cases/<id>/`. |
| `dependencies` | Exact `CatalogEntryRef` values: `sourceId`, `kind` (`plugin`/`resource`/`case`), `entryId`, and `revision`. |

A case dependency is resolved from the workspace selection at run time. The
revision is exact; a copied or edited entry must update the pin. Resource
dependencies are exposed to the case as `ctx.data.*`; the binding input name
is the first argument, for example
`context.data.json('sample-users', 'content.json')`.

### `asset.json`

Required fields: `id`, `kind`, `name`, `description`, and `version`.

Supported `kind` values: `protocol`, `code`, `knowledge`,
`protobuf-descriptor-set`, `mock-rules`, and `dataset`.

Exactly one of these content forms is required:

- inline `content` (a JSON object, array, or string), or
- `repository` plus `defaultVersionPolicy` (`fixed`, `track-branch`, or
  `follow-build`).

Inline content is fixed by definition and materializes as `content.json`
(objects and arrays) or `content.txt` (strings). A `dataset` resource is read
by cases through `ctx.data.bytes/text/csv/json`. The directory name must equal
the asset `id`.

## Versioning

- Plugin and resource versions are semver. Bump `version` for every published
  behavior or content change.
- A case has no version field; its catalog revision is the content digest of
  `case.json` plus every listed file. Any edit produces a new revision.
- Published revisions are immutable. Do not rewrite history or silently change
  content under the same version.
- Dependency pins are exact revisions, not branches. Update the pin in the same
  pull request that changes the target entry.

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

Build and install the open-source Vilox Lab app from the main repository's
`lab/app` directory, then create a workspace whose app IDs are
`dev.vilox.lab`. The login and overlay samples do not need the Lab backend;
they exercise local UI state.

The dataset sample additionally needs the asset installed and mounted with the
binding input `sample-users`:

```json
{
  "input": "sample-users",
  "entryRef": {
    "sourceId": "vilox-community-assets",
    "kind": "resource",
    "entryId": "sample-users",
    "revision": "sha256:12808ddd29db374c65acea6933938f52ccae05ae0f6c8658698799e40329272d"
  },
  "versionPolicy": "fixed"
}
```

Pass that binding with the `catalog.plan` / `catalog.apply` request that
installs the resource. The revision is the SHA-256 of `asset.json` itself, not
of the embedded content.

## License

MIT License. See [LICENSE](LICENSE).

## 中文说明

本仓是 Vilox 的社区生态仓，按目录源约定提供三类条目：

- `plugins/<id>/`：`plugin.json` 加源码；插件在安装时本机编译，不提交二进制。
- `cases/<id>/`：`case.json` 加 `.vilox.ts` 用例；依赖必须钉精确 revision。
- `assets/<id>/`：`asset.json`；支持 inline `dataset`，用例通过 `ctx.data`
  按绑定名读取。

目录名必须与 manifest 里的 `id` 一致。新增条目时一次 PR 只放一个条目，先跑
JSON 校验、插件编译和目录源扫描，再提交。示例用例针对开源 Vilox Lab
（`dev.vilox.lab`），复制后把 `app.id` 和定位器换成自己的 App 即可。
