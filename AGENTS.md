# managed-services-platform-cdktf

This repository holds the generated Go bindings for the Terraform providers that MSP uses. The MSP generator in sourcegraph/sourcegraph (`dev/managedservicesplatform`) imports them, and it is the only consumer. Each `<name>.cdktf.yaml` file configures one module under `gen/<name>`, and `make <name>` regenerates it with [cdktf-provider-gen](https://github.com/sourcegraph/cdktf-provider-gen). Never edit `gen/` by hand.

## Every change ships in two PRs

1. In this repository, change `<name>.cdktf.yaml`, then run `mise install && make install && make <name>`. Commit the config and `gen/<name>` together, open a PR, and merge it. If jsii-pacmak fails with mise's `No version is set for shim: go`, export `MISE_GO_VERSION` and `MISE_NODE_VERSION` from `.tool-versions` and rerun. jsii-pacmak runs `go` in a temporary directory that `.tool-versions` doesn't cover.
2. In sourcegraph/sourcegraph, pin the merge commit with `go get github.com/sourcegraph/managed-services-platform-cdktf/gen/<name>@<merge commit>`, then run `go mod tidy`. Before the first PR merges, pin its head commit so CI can run, and re-pin after the merge.

## `google`, `google_beta`, and `cloudflare` generate only listed resources

The full `google` and `google-beta` providers exceed Go's 500 MiB module size limit. Go enforces that limit itself, so skipping the module proxy doesn't help. The `resources` list in these three configs names every Go package MSP imports, and nothing else gets generated. Other providers are small and generate every resource.

If MSP code imports a package that isn't listed, its build fails with `module github.com/sourcegraph/managed-services-platform-cdktf/gen/google@... found, but does not contain package .../<package>`. To add the resource:

1. Work out its package name. It is the Terraform type with underscores removed, after dropping the provider prefix: `google_alloydb_cluster` becomes `alloydbcluster`. Data sources start with `data` and keep the prefix: `datagooglealloydbcluster`. `google-beta` types keep `google`: `googlecomputebackendserviceiammember`. The [cdktf-provider-gen README](https://github.com/sourcegraph/cdktf-provider-gen#generating-only-some-resources) has the full rule.
2. Add it to `resources` in alphabetical order, then run `make <name>`. It takes about a minute. If the name is wrong, the generator fails with `resources not found in provider: <package>`.
3. Ship the change in the two PRs described above.

To list what MSP imports, run this from a sourcegraph/sourcegraph checkout. Also check open MSP PRs before you remove an entry:

```sh
rg -o --no-filename 'managed-services-platform-cdktf/gen/(google|google_beta|cloudflare)/[a-z0-9]+' -g '*.go' | sort -u
```

## Upgrading a provider

Read the MSP upgrade rules in sourcegraph/sourcegraph's `dev/managedservicesplatform/AGENTS.md` first. To upgrade, bump `version` in the config and regenerate. If generation fails with `resources not found in provider`, the new version renamed or removed a resource MSP uses. Find its replacement in the provider changelog, then update both the list here and the MSP code.

After you regenerate a provider without a `resources` list, check its size with `du -s --apparent-size --block-size=1M gen/<name>`. Add a list once a module passes about 400 MiB.

## The generator is pinned to the `cdktf-0.21` branch

MSP still uses HashiCorp CDKTF 0.21, so `go.mod` pins cdktf-provider-gen from its `cdktf-0.21` branch, and the Makefile passes `--cdktf-version`. The generator's `main` branch targets CDK-Terrain: it renames that flag to `--cdktn-version` and changes the import paths in the generated code. Move to `main` only as part of migrating MSP to CDK-Terrain.
