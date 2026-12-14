# workbenches-operator documentation

This directory holds the **Workbenches CR API reference** — documentation for
the `components.platform.opendatahub.io/v1alpha1` API group served by the
workbenches operator.

- [`api-reference.md`](api-reference.md) — generated reference for the
  cluster-scoped singleton `Workbenches` CR (`spec`, `status`, validation
  rules, defaults), including the supporting types (`Ingress`,
  `ComponentRelease`, `Distribution`, `ODHNotebookControllerProbeSpec`,
  `WorkbenchesV2Spec`).

## Regenerating

`api-reference.md` is **generated** by
[crd-ref-docs](https://github.com/elastic/crd-ref-docs) from the Go API types
in [`api/v1alpha1`](../api/v1alpha1) — it is not a second source of truth:

```bash
make docs-sync            # regenerate docs/api-reference.md
make docs-verify-sync     # verify the committed reference matches the types
```

Configuration lives in [`crd-ref-docs.yaml`](crd-ref-docs.yaml). CI
(`lint.yml` → `verify-docs-sync`) fails a pull request when the committed
reference drifts from `api/v1alpha1`, so always run `make docs-sync` after
changing CRD types or their doc comments and commit the result together.

> Note: kubebuilder doc comments on the types are also embedded into the CRD
> schema as field descriptions — a doc-comment change is a (non-breaking)
> CRD change and shows up in `make manifests` output.

## Related documentation

- Product-level notebooks / workbench images documentation lives in the
  [opendatahub-io/notebooks](https://github.com/opendatahub-io/notebooks)
  repository (`docs/`) — ImageStream labels/annotations, Notebook annotations
  and IDE runtime configuration (see RHAI-57437).
- The shipped CRD itself: [`config/crd/bases`](../config/crd/bases) (Helm
  chart copy synced by `make chart-sync-crd`).
