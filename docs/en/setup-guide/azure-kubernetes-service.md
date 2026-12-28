Language: English | [日本語](/docs/ja/setup-guide/azure-kubernetes-service.md)

# Using KHI with Azure Kubernetes Service (AKS)

KHI reads AKS audit logs, Kubernetes events, container logs, node logs and Azure activity logs from an Azure Monitor Log Analytics workspace, or AKS audit logs exported to an Azure Storage account, and visualizes them on timelines with the same parser used for GKE and OSS Kubernetes clusters.

> [!NOTE]
> The AKS support is in preview. The audit logs, Kubernetes events (`KubeEvents`), container logs (`ContainerLogV2`), node logs (`Syslog`) and Azure activity logs (`AzureActivity`) are supported for now.
> The published KHI container images do not include the AKS support. Build KHI from this repository as described in [Running with Azure Kubernetes Service (AKS)](/README.md#running-with-azure-kubernetes-service-aks).

| KHI feature | Source | Default | Required setup |
| --- | --- | --- | --- |
| Kubernetes Audit Logs | `AKSAuditAdmin`, `AKSAudit` or `AzureDiagnostics` | Enabled | [1](#1-send-aks-audit-logs-to-a-log-analytics-workspace) |
| Kubernetes Event Logs | `KubeEvents` | Disabled | [2](#2-optional-collect-kubernetes-events-container-logs-and-node-logs-with-container-insights) |
| Kubernetes Container Logs | `ContainerLogV2` | Disabled | [2](#2-optional-collect-kubernetes-events-container-logs-and-node-logs-with-container-insights) |
| Kubernetes Node Logs | `Syslog` | Disabled | [2](#2-optional-collect-kubernetes-events-container-logs-and-node-logs-with-container-insights) |
| Azure Activity Logs | `AzureActivity` | Disabled | [3](#3-optional-send-azure-activity-logs-to-the-workspace) |
| Azure Kubernetes Service Log Files (inspection type) | `PT1H.json` blobs in a storage account | - | [Reading audit logs exported to a storage account](#reading-audit-logs-exported-to-a-storage-account) |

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
| --- | --- | --- | --- |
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
| --- | --- | --- |
| Kubernetes Event Logs | `KubeEvents` | Disabled by default because the table exists only when Container insights is enabled. A query to a missing table fails the inspection. |
| Kubernetes Container Logs | `ContainerLogV2` | Disabled by default because of its volume. Use **Namespaces (Container logs)** to limit the namespaces. Requires the ContainerLogV2 schema (default for new clusters). |
| Kubernetes Node Logs | `Syslog` | Disabled by default. Requires `--enable-syslog`. Logs are shown per node and process (e.g. `kubelet`, `containerd`). |

Container insights collects only `Warning` events by default. To include `Normal` events (such as `Scheduled` and `ScalingReplicaSet`), set `kube_events.normal_events_collect_enabled` in the [agent ConfigMap](https://learn.microsoft.com/azure/azure-monitor/containers/container-insights-data-collection-configmap).
The **Kubernetes Event Logs** feature adds each event to the timeline of its involved object. Because `KubeEvents` has no API version column, the events of non built-in kinds are shown under the `unknown` API version.

## 3. (Optional) Send Azure activity logs to the workspace

The **Azure Activity Logs** feature shows the management operations of the cluster and its agent pools, such as creation, update, scaling, upgrade and deletion, from the `AzureActivity` table.
Create a diagnostic setting on the subscription that sends the `Administrative` category to the same workspace.

```bash
az monitor diagnostic-settings subscription create \
  --name khi-activity \
  --location <region> \
  --workspace "<workspace resource ID>" \
  --logs '[{"category":"Administrative","enabled":true}]'
```

The feature is disabled by default because the table exists only after the diagnostic setting is created. A query to a missing table fails the inspection.
The operations are shown under `<resource group>` > `<cluster>` (> `agentpools` > `<agent pool>`), and each operation has its own timeline named `<operation>-<correlation ID>` with its start and its result.
A successful `write` operation marks the cluster or the agent pool as existing because activity logs do not distinguish creation from update.

## 4. Grant permissions

The identity running KHI needs the **Log Analytics Reader** role (or any role with `Microsoft.OperationalInsights/workspaces/query/*/read`) on the workspace.

## 5. Provide credentials to KHI

KHI uses [`DefaultAzureCredential`](https://learn.microsoft.com/azure/developer/go/sdk/authentication/credential-chains#defaultazurecredential-overview), which tries environment variables, workload identity, managed identity, Azure CLI and Azure Developer CLI in this order.

- Running the KHI binary on your machine: run `az login`.
- Running the KHI container: pass a service principal through environment variables.

Create `azure.env` readable only by you before you write the secret to it:

```bash
(umask 077 && touch azure.env) && chmod 600 azure.env
```

Then write the service principal to `azure.env` with a text editor, not on the command line, so that the secret is not left in the shell history.

```text
AZURE_TENANT_ID=<tenant ID>
AZURE_CLIENT_ID=<client ID>
AZURE_CLIENT_SECRET=<client secret>
```

```bash
docker run -p 127.0.0.1:8080:8080 --env-file azure.env <KHI image>
```

## 6. Run the inspection

1. Select **Azure Kubernetes Service** on the inspection type dialog.
2. Fill the parameters:
   - **Log Analytics workspace ID**: the workspace ID (GUID) shown on the Overview page of the workspace.
   - **Cluster name or resource ID**: the AKS cluster name, or the resource ID to distinguish clusters with the same name in the workspace.
   - **Audit log table**: `AKSAuditAdmin` (default), `AKSAudit`, `AzureDiagnostics/kube-audit-admin` or `AzureDiagnostics/kube-audit`.
   - **Namespaces (Container logs)**: only when Kubernetes Container Logs is enabled. Leave it empty for all namespaces.
   - **End time** and **Duration**.
3. Run the inspection. The KQL query sent to the workspace is shown in the query list of the inspection.

## Reading audit logs exported to a storage account

KHI can also read the audit logs that a diagnostic setting archives to an Azure Storage account. No Azure credentials are needed for KHI in this mode.

1. Create a diagnostic setting on the AKS cluster that sends `kube-audit-admin` (or `kube-audit`) to a storage account.

   ```bash
   az monitor diagnostic-settings create \
     --name khi-audit-archive \
     --resource "$(az aks show -g <resource group> -n <cluster name> --query id -o tsv)" \
     --storage-account "<storage account resource ID>" \
     --logs '[{"category":"kube-audit-admin","enabled":true}]'
   ```

2. Download the blobs of the period from the `insights-logs-kube-audit-admin` (or `insights-logs-kube-audit`) container. Each blob holds the logs of an hour under `resourceId=.../y=<year>/m=<month>/d=<day>/h=<hour>/m=00/PT1H.json`.

   ```bash
   az storage blob download-batch --account-name <storage account> --source insights-logs-kube-audit-admin \
     --destination ./aks-audit --auth-mode login \
     --pattern 'resourceId=/SUBSCRIPTIONS/<SUBSCRIPTION ID>/RESOURCEGROUPS/<RESOURCE GROUP>/PROVIDERS/MICROSOFT.CONTAINERSERVICE/MANAGEDCLUSTERS/<CLUSTER NAME>/y=2026/m=01/d=10/h=0[3-5]/*'
   find ./aks-audit -name PT1H.json | sort | xargs cat > aks-audit.json
   ```

3. Select **Azure Kubernetes Service Log Files** on the inspection type dialog and upload the file. The file must contain the logs of one cluster because KHI does not distinguish clusters in the file; the upload is rejected otherwise. The resource ID in the pattern is in upper case as in the blob names.

KHI reads the JSON Lines records (`properties.log` holds the audit event), the older `{"records": [...]}` format and raw kube-apiserver audit events. Records of other categories and truncated audit events are skipped.
