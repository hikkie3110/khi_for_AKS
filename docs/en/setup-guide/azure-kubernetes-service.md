# Using KHI with Azure Kubernetes Service (AKS)

KHI reads AKS audit logs from an Azure Monitor Log Analytics workspace and visualizes them on timelines with the same parser used for GKE and OSS Kubernetes clusters.

> [!NOTE]
> The AKS support is in preview. Only the Kubernetes audit logs are supported for now.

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

## 2. Grant permissions

The identity running KHI needs the **Log Analytics Reader** role (or any role with `Microsoft.OperationalInsights/workspaces/query/*/read`) on the workspace.

## 3. Provide credentials to KHI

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

## 4. Run the inspection

1. Select **Azure Kubernetes Service** on the inspection type dialog.
2. Fill the parameters:
   - **Log Analytics workspace ID**: the workspace ID (GUID) shown on the Overview page of the workspace.
   - **Cluster name or resource ID**: the AKS cluster name, or the resource ID to distinguish clusters with the same name in the workspace.
   - **Audit log table**: `AKSAuditAdmin` (default), `AKSAudit`, `AzureDiagnostics/kube-audit-admin` or `AzureDiagnostics/kube-audit`.
   - **End time** and **Duration**.
3. Run the inspection. The KQL query sent to the workspace is shown in the query list of the inspection.
