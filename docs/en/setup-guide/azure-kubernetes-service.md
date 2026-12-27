# Using KHI with Azure Kubernetes Service (AKS)

KHI reads AKS audit logs, Kubernetes events, container logs and node logs from an Azure Monitor Log Analytics workspace and visualizes them on timelines with the same parser used for GKE and OSS Kubernetes clusters.

> [!NOTE]
> The AKS support is in preview. The audit logs, Kubernetes events (`KubeEvents`), container logs (`ContainerLogV2`) and node logs (`Syslog`) are supported for now.

## 1. Send AKS audit logs to a Log Analytics workspace

Create a diagnostic setting on the AKS cluster that sends `kube-audit-admin` (or `kube-audit`) to a Log Analytics workspace.
Choose **Resource specific** as the destination table to store the logs in the `AKSAuditAdmin` (or `AKSAudit`) table.

```bash
az monitor diagnostic-settings create \
  --name khi-audit \
  --resource "$(az aks show -g <resource group> -n <cluster name> --query id -o tsv)" \
  --workspace "<workspace resource ID>" \
  --export-to-resource-specific true \
  --logs '[{"category":"kube-audit-admin","enabled":true}]'
```

| Category | Table (resource specific) | Table (Azure diagnostics) | Contents |
|---|---|---|---|
| `kube-audit-admin` | `AKSAuditAdmin` | `AzureDiagnostics` | All requests except `get` and `list`. Recommended. |
| `kube-audit` | `AKSAudit` | `AzureDiagnostics` | All requests. Much larger. |

The Azure diagnostics mode is also supported, but the `log_s` column may be truncated for large requests and these logs are skipped.

## 2. (Optional) Collect Kubernetes events, container logs and node logs with Container insights

Kubernetes events, container logs and node logs are read from the tables that [Container insights](https://learn.microsoft.com/azure/azure-monitor/containers/kubernetes-monitoring-enable) writes to the same workspace.

```bash
az aks enable-addons -a monitoring -g <resource group> -n <cluster name> \
  --workspace-resource-id "<workspace resource ID>" \
  --enable-syslog
```

| KHI feature | Table | Notes |
|---|---|---|
| Kubernetes Event Logs | `KubeEvents` | Disabled by default because the table exists only when Container insights is enabled. A query to a missing table fails the inspection. |
| Kubernetes Container Logs | `ContainerLogV2` | Disabled by default because of its volume. Use **Namespaces (Container logs)** to limit the namespaces. Requires the ContainerLogV2 schema (default for new clusters). |
| Kubernetes Node Logs | `Syslog` | Disabled by default. Requires `--enable-syslog`. Logs are shown per node and process (e.g. `kubelet`, `containerd`). |

Container insights collects only `Warning` events by default. To include `Normal` events (such as `Scheduled` and `ScalingReplicaSet`), set `kube_events.normal_events_collect_enabled` in the [agent ConfigMap](https://learn.microsoft.com/azure/azure-monitor/containers/container-insights-data-collection-configmap).
The **Kubernetes Event Logs** feature adds each event to the timeline of its involved object. Because `KubeEvents` has no API version column, the events of non built-in kinds are shown under the `unknown` API version.

## 3. Grant permissions

The identity running KHI needs the **Log Analytics Reader** role (or any role with `Microsoft.OperationalInsights/workspaces/query/*/read`) on the workspace.

## 4. Provide credentials to KHI

KHI uses [`DefaultAzureCredential`](https://learn.microsoft.com/azure/developer/go/sdk/authentication/credential-chains#defaultazurecredential-overview), which tries environment variables, workload identity, managed identity, Azure CLI and Azure Developer CLI in this order.

- Running the KHI binary on your machine: run `az login`.
- Running the KHI container: pass a service principal through environment variables.

```bash
docker run -p 127.0.0.1:8080:8080 \
  -e AZURE_TENANT_ID=<tenant ID> \
  -e AZURE_CLIENT_ID=<client ID> \
  -e AZURE_CLIENT_SECRET=<client secret> \
  <KHI image>
```

## 5. Run the inspection

1. Select **Azure Kubernetes Service** on the inspection type dialog.
2. Fill the parameters:
   - **Log Analytics workspace ID**: the workspace ID (GUID) shown on the Overview page of the workspace.
   - **Cluster name or resource ID**: the AKS cluster name, or the resource ID to distinguish clusters with the same name in the workspace.
   - **Audit log table**: `AKSAuditAdmin` (default), `AKSAudit`, `AzureDiagnostics/kube-audit-admin` or `AzureDiagnostics/kube-audit`.
   - **Namespaces (Container logs)**: only when Kubernetes Container Logs is enabled. Leave it empty for all namespaces.
   - **End time** and **Duration**.
3. Run the inspection. The KQL query sent to the workspace is shown in the query list of the inspection.
