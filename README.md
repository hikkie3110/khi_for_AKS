<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./docs/images/logo-dark.svg">
    <img alt="Kubernetes History Inspector" src="./docs/images/logo-light.svg" width="50%">
  </picture>
</p>
<table align="center">
  <tr>
    <td align="center">
      Language: English | <a href="./README.ja.md">日本語</a>
    </td>
  </tr>
  <tr>
    <td align="center">
      <a href="https://github.com/GoogleCloudPlatform/khi/releases"><img src="https://img.shields.io/github/v/release/GoogleCloudPlatform/khi" alt="GitHub Release"></a>
      <a href="https://github.com/GoogleCloudPlatform/khi/actions/workflows/pullrequest.yaml"><img src="https://github.com/GoogleCloudPlatform/khi/actions/workflows/pullrequest.yaml/badge.svg" alt="PR Tests"></a>
      <a href="https://opensource.org/licenses/Apache-2.0"><img src="https://img.shields.io/badge/License-Apache_2.0-blue.svg" alt="License"></a>
    </td>
  </tr>
</table>

[![Kubernetes History Inspector Demo](./docs/images/thumbnail.png)](https://github.com/user-attachments/assets/591357d0-9402-4dd1-b30f-6ae7e25b5cc9)

<hr/>

> [!NOTE]
> This repository is a fork of [GoogleCloudPlatform/khi](https://github.com/GoogleCloudPlatform/khi) that adds support for **Azure Kubernetes Service (AKS)** (preview) while keeping all the Google Cloud features.
> The container images on `gcr.io/kubernetes-history-inspector` are built from the upstream repository and do not include the AKS support. To use KHI with AKS, [build KHI from this repository](#running-with-azure-kubernetes-service-aks).

# Kubernetes History Inspector

Kubernetes History Inspector (KHI) is a rich log visualization tool for Kubernetes clusters. KHI transforms vast quantities of logs into an interactive, comprehensive timeline view.
This makes it an invaluable tool for troubleshooting complex issues that span multiple components within your Kubernetes clusters. Also, KHI is agentless, allowing anyone to access its features without a complicated process.

<table width="100%">
  <thead>
    <tr>
      <th width="50%" align="center">Timeline view</th>
      <th width="50%" align="center">Topology view</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td valign="top" align="center">
        <img alt="Timeline view" src="./docs/images/timeline.png" width="100%">
        <p align="left">Timeline view visualizes resource status change timings with timeline charts and manifest diffs from Kubernetes audit logs.</p>
      </td>
      <td valign="top" align="center">
        <img alt="Topology view" src="./docs/images/topology-view.png" width="100%">
        <p align="left">Topology view visualizes relationships among Kubernetes resources, solely from kube-apiserver audit logs.</p>
      </td>
    </tr>
  </tbody>
</table>

## Getting started

The easiest way to try KHI is using [Cloud Shell](https://shell.cloud.google.com), where the metadata server is available without requiring initial credential setup.

### Running in Cloud Shell

1. Open [Cloud Shell](https://shell.cloud.google.com)
2. Run the following command:

   ```bash
   docker run -p 127.0.0.1:8080:8080 gcr.io/kubernetes-history-inspector/release:latest
   ```

3. Click the link `http://localhost:8080` on the terminal and start working with KHI!

### Running in environment without a metadata server (Local PC, etc.)

<details>

If you want to run KHI in an environment where the metadata server is not available, you can use Application Default Credentials (ADC) by mounting your ADC file from your host filesystem to the container.

#### For Linux, MacOS or WSL

```bash
gcloud auth application-default login
docker run \
 -p 127.0.0.1:8080:8080 \
 -v ~/.config/gcloud/application_default_credentials.json:/root/.config/gcloud/application_default_credentials.json:ro \
 gcr.io/kubernetes-history-inspector/release:latest
```

#### For Windows PowerShell

```bash
gcloud auth application-default login
docker run `
-p 127.0.0.1:8080:8080 `
-v $env:APPDATA\gcloud\application_default_credentials.json:/root/.config/gcloud/application_default_credentials.json:ro `
gcr.io/kubernetes-history-inspector/release:latest
```

</details>

### Running with Azure Kubernetes Service (AKS)

The AKS support is available only when KHI is built from this repository. The build requires Go, Node.js and `make` (see the [Development Guide](/docs/en/development-contribution/development-guide.md) for the versions).

```bash
git clone https://github.com/hikkie3110/khi_for_AKS.git
cd khi_for_AKS
make setup
make build
az login
./khi
```

Open `http://localhost:8080` and select **Azure Kubernetes Service** on the new inspection dialog. To prepare the Log Analytics workspace, the permissions and the credentials, read [Using KHI with Azure Kubernetes Service (AKS)](/docs/en/setup-guide/azure-kubernetes-service.md).

<details>
<summary>Running as a container</summary>

Build the frontend before the image because the Docker build context does not include the frontend sources. Pass a service principal to the container because the image has no Azure CLI.

```bash
make setup
make build-web
docker build -t khi-aks .
```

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
docker run -p 127.0.0.1:8080:8080 --env-file azure.env khi-aks
```

</details>

---

- For running KHI in automated workflows (CI/CD, alert triggers, etc.) without starting the web server, see the [Job Mode Guide](/docs/en/setup-guide/job-mode.md).
- For container image variants (`latest-slim`), MCP server endpoints, host validation, and remote storage options, see the [Server Options & Container Variants Guide](/docs/en/setup-guide/server-options.md).
- To build KHI from source code, see the [Development Guide](/docs/en/development-contribution/development-guide.md).
- For more details, try [Getting started](/docs/en/tutorial/getting-started.md).

## Supported Products & Environments

### Kubernetes cluster

- Google Cloud
  - [Google Kubernetes Engine](https://cloud.google.com/kubernetes-engine/docs/concepts/kubernetes-engine-overview)
  - [Managed Airflow (Cloud Composer)](https://cloud.google.com/composer/docs/composer-3/composer-overview)
  - [GKE on AWS](https://cloud.google.com/kubernetes-engine/multi-cloud/docs/aws/concepts/architecture)
  - [GKE on Azure](https://cloud.google.com/kubernetes-engine/multi-cloud/docs/azure/concepts/architecture)
  - [GDCV for Baremetal](https://cloud.google.com/kubernetes-engine/distributed-cloud/bare-metal/docs/concepts/about-bare-metal)
  - [GDCV for VMware](https://cloud.google.com/kubernetes-engine/distributed-cloud/vmware/docs/overview)

- Microsoft Azure (preview)
  - [Azure Kubernetes Service](https://learn.microsoft.com/azure/aks/what-is-aks) ([Setup guide](/docs/en/setup-guide/azure-kubernetes-service.md))

- Other
  - kube-apiserver audit logs as JSONlines ([Tutorial](/docs/en/setup-guide/oss-kubernetes-clusters.md))

### Logging backend

- Google Cloud
  - Cloud Logging (Primary log source for all clusters on Google Cloud)
  - Cloud Asset Inventory (Supplementary: used optionally to reconstruct initial state snapshots for pre-existing resources)

- Microsoft Azure (preview)
  - Azure Monitor Logs (Log Analytics workspace): AKS audit logs (`AKSAuditAdmin`, `AKSAudit`, `AzureDiagnostics`), Kubernetes events (`KubeEvents`), container logs (`ContainerLogV2`), node logs (`Syslog`), AKS management operations (`AzureActivity`)
  - Azure Storage account: AKS audit logs exported by a diagnostic setting (file upload)

- Other
  - Log file upload ([Tutorial](/docs/en/setup-guide/oss-kubernetes-clusters.md))

### Supported environment

- Latest Google Chrome
- `docker` command

> [!IMPORTANT]
> We only test KHI on the latest version of Google Chrome.
> KHI may work with other browsers, but we do not provide support if it does not.

## Environment Setup Guide

### Google Cloud

Read [Google Cloud Permissions & Configuration Guide](/docs/en/setup-guide/google-cloud-permissions.md).

### Azure Kubernetes Service

Read [Using KHI with Azure Kubernetes Service (AKS)](/docs/en/setup-guide/azure-kubernetes-service.md).

### OSS Kubernetes

Read [Using KHI with OSS Kubernetes Clusters - Example with Loki](/docs/en/setup-guide/oss-kubernetes-clusters.md).

## User Guide

Please refer to the [User Guide](/docs/en/guide/00-introduction.md) for detailed usage.

## Development Contribution Guide

If you'd like to contribute to the project KHI, read [Contribution Guide](/docs/en/development-contribution/contributing.md) and then follow [Development Guide](/docs/en/development-contribution/development-guide.md)

## Disclaimer

Please note that this tool is not an officially supported Google Cloud product. If you find any issues and have a feature request, [file a Github issue on the upstream repository](https://github.com/GoogleCloudPlatform/khi/issues/new?template=Blank+issue) and we are happy to check them on best-effort basis.

The Azure Kubernetes Service support is developed in [this fork](https://github.com/hikkie3110/khi_for_AKS) and is neither provided nor supported by Google or Microsoft. Report the issues of the Azure features [on this repository](https://github.com/hikkie3110/khi_for_AKS/issues), not on the upstream repository.

> [!IMPORTANT]
> Do not expose KHI port on the internet.
> KHI itself is not providing any authentication or authorization features and KHI is intended to be accessed from its local user.
