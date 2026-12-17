# API Reference

## Packages
- [components.platform.opendatahub.io/v1alpha1](#componentsplatformopendatahubiov1alpha1)


## components.platform.opendatahub.io/v1alpha1

Package v1alpha1 contains API Schema definitions for the components v1alpha1 API group.

### Resource Types
- [Workbenches](#workbenches)



#### ComponentRelease



ComponentRelease tracks release metadata for a deployed component.



_Appears in:_
- [WorkbenchesStatus](#workbenchesstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ |  |  | Required: \{\} <br />Required: \{\} <br /> |
| `version` _string_ |  |  |  |
| `repoUrl` _string_ |  |  |  |


#### Distribution



Distribution reports the distribution context the module has reconciled against.



_Appears in:_
- [WorkbenchesStatus](#workbenchesstatus)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is the distribution name (e.g. OpenDataHub, SelfManagedRHOAI, Standalone). |  | Enum: [OpenDataHub SelfManagedRHOAI Standalone] <br />MaxLength: 64 <br /> |
| `version` _string_ | version is the distribution version the module has reconciled against. |  | MaxLength: 64 <br /> |


#### Ingress



Ingress identifies a Gateway available for namespace ingress assignment.



_Appears in:_
- [WorkbenchesSpec](#workbenchesspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `name` _string_ | name is matched against the Namespace's opendatahub.io/ingress-name annotation. |  | MaxLength: 63 <br />MinLength: 1 <br /> |
| `gatewayName` _string_ | gatewayName is the name of the parent Gateway. |  | MaxLength: 253 <br />MinLength: 1 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*$` <br /> |
| `gatewayNamespace` _string_ | gatewayNamespace is the namespace of the parent Gateway. |  | MaxLength: 63 <br />MinLength: 1 <br />Pattern: `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$` <br /> |
| `hostname` _string_ | hostname is optional ingress metadata forwarded to the notebook controller. |  | MaxLength: 253 <br />Pattern: `^([a-z0-9]([-a-z0-9]*[a-z0-9])?(\.[a-z0-9]([-a-z0-9]*[a-z0-9])?)*)?$` <br /> |
| `isDefault` _boolean_ | isDefault selects this entry when the Namespace has no ingress annotation. |  |  |


#### ODHNotebookControllerProbeSpec



ODHNotebookControllerProbeSpec configures workbench liveness and readiness probes.



_Appears in:_
- [WorkbenchesSpec](#workbenchesspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `timeoutSeconds` _integer_ | timeoutSeconds is the timeout in seconds enforced on existing liveness and readiness<br />probes of the main workbench container and its injected kube-rbac-proxy sidecar.<br />Startup probes and other probe settings are not changed. | 1 | Maximum: 2.147483647e+09 <br />Minimum: 1 <br /> |


#### Workbenches



Workbenches is the Schema for the workbenches API.





| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `apiVersion` _string_ | `components.platform.opendatahub.io/v1alpha1` | | |
| `kind` _string_ | `Workbenches` | | |
| `kind` _string_ | Kind is a string value representing the REST resource this object represents.<br />Servers may infer this from the endpoint the client submits requests to.<br />Cannot be updated.<br />In CamelCase.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#types-kinds |  | Optional: \{\} <br /> |
| `apiVersion` _string_ | APIVersion defines the versioned schema of this representation of an object.<br />Servers should convert recognized schemas to the latest internal value, and<br />may reject unrecognized values.<br />More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#resources |  | Optional: \{\} <br /> |
| `metadata` _[ObjectMeta](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.33/#objectmeta-v1-meta)_ | Refer to Kubernetes API documentation for fields of `metadata`. |  |  |
| `spec` _[WorkbenchesSpec](#workbenchesspec)_ |  |  |  |
| `status` _[WorkbenchesStatus](#workbenchesstatus)_ |  |  |  |


#### WorkbenchesSpec



WorkbenchesSpec defines the desired state of Workbenches.



_Appears in:_
- [Workbenches](#workbenches)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `managementState` _string_ | managementState indicates whether this component should be managed by the operator.<br />Set to one of the following values:<br />- "Managed" : the operator is actively managing the component and trying to keep it active.<br />              It will only upgrade the component if it is safe to do so<br />- "Removed" : the operator is actively managing the component and will not install it,<br />              or if it is installed, the operator will try to remove it<br />Valid values are "Managed" and "Removed". | Managed | Enum: [Managed Removed] <br /> |
| `workbenchNamespace` _string_ | workbenchNamespace is a legacy field retained for JupyterHub-era notebook<br />namespaces (for example rhods-notebooks on RHOAI). Notebook-controller<br />operands deploy into the resolved APPLICATIONS_NAMESPACE (falls back by<br />platform to opendatahub or redhat-ods-applications when unset/invalid);<br />this field names the separate legacy notebooks namespace the operator ensures<br />for Notebook CR placement. When unset, defaults to opendatahub (ODH) or<br />rhods-notebooks (SelfManagedRhoai). Immutable after initial creation. |  | MaxLength: 63 <br />Pattern: `^([a-z0-9]([-a-z0-9]*[a-z0-9])?)?$` <br /> |
| `gatewayDomain` _string_ | gatewayDomain is the domain for the data science gateway.<br />Projected by the orchestrator from the platform GatewayConfig. |  | MaxLength: 253 <br /> |
| `ingresses` _[Ingress](#ingress) array_ | ingresses are Gateway assignments projected by the orchestrator.<br />An empty list preserves the notebook controller's default Gateway fallback. |  |  |
| `platform` _string_ | platform identifies the platform type (OpenDataHub, SelfManagedRhoai).<br />Projected by the orchestrator. |  | Enum: [OpenDataHub SelfManagedRhoai] <br /> |
| `mlflowEnabled` _boolean_ | mlflowEnabled indicates whether the MLflow integration is active.<br />Projected by the orchestrator from DSC MLflowOperator state. |  |  |
| `odhNotebookControllerProbe` _[ODHNotebookControllerProbeSpec](#odhnotebookcontrollerprobespec)_ | odhNotebookControllerProbe configures the notebook controller workbench probe policy.<br />When omitted, the notebook controller enforces the Kubernetes default timeout of 1 second. |  | Optional: \{\} <br /> |
| `workbenchesV2` _[WorkbenchesV2Spec](#workbenchesv2spec)_ | workbenchesV2 configures the workbenches-v2 submodule.<br />When omitted, workbenches-v2 is not deployed (equivalent to managementState: Removed). |  | Optional: \{\} <br /> |


#### WorkbenchesStatus



WorkbenchesStatus defines the observed state of Workbenches.



_Appears in:_
- [Workbenches](#workbenches)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `conditions` _[Condition](https://kubernetes.io/docs/reference/generated/kubernetes-api/v1.33/#condition-v1-meta) array_ | conditions represent the latest available observations of the component's state. |  |  |
| `releases` _[ComponentRelease](#componentrelease) array_ | releases tracks the deployed component versions. |  |  |
| `observedGeneration` _integer_ | observedGeneration is the most recent generation observed by the controller. |  |  |
| `distribution` _[Distribution](#distribution)_ | distribution reflects the distribution context the module has reconciled against. |  |  |
| `phase` _string_ | phase is the overall lifecycle phase of the component. |  | Enum: [Pending Initializing Ready Upgrading Degraded Failed] <br /> |
| `applicationsNamespace` _string_ | applicationsNamespace is the resolved namespace where notebook-controller<br />operands and the platform ConfigMap are deployed: APPLICATIONS_NAMESPACE<br />when set and DNS-1123 valid; otherwise the platform default (opendatahub<br />for OpenDataHub, redhat-ods-applications for SelfManagedRhoai). |  | MaxLength: 63 <br /> |
| `workbenchNamespace` _string_ | workbenchNamespace echoes spec.workbenchNamespace (legacy JupyterHub-era<br />notebooks namespace). It is not the operand deploy target; see<br />status.applicationsNamespace. |  |  |


#### WorkbenchesV2Spec



WorkbenchesV2Spec configures the workbenches-v2 submodule.



_Appears in:_
- [WorkbenchesSpec](#workbenchesspec)

| Field | Description | Default | Validation |
| --- | --- | --- | --- |
| `managementState` _string_ | managementState indicates whether the workbenches-v2 submodule should be deployed. | Removed | Enum: [Managed Removed] <br /> |


