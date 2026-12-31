<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./docs/images/logo-dark.svg">
    <img alt="Kubernetes History Inspector" src="./docs/images/logo-light.svg" width="50%">
  </picture>
</p>
<table align="center">
  <tr>
    <td align="center">
      Language: <a href="./README.md">English</a> | 日本語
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

[![Kubernetes History Inspector Demo](./docs/images/thumbnail.png)](https://github.com/user-attachments/assets/2a735154-1684-4575-a18d-177c012e1a09)

<hr/>

> [!NOTE]
> このリポジトリは [GoogleCloudPlatform/khi](https://github.com/GoogleCloudPlatform/khi) のフォークです。Google Cloud の機能はそのまま残し、**Azure Kubernetes Service (AKS)** への対応（プレビュー）を追加しています。
> `gcr.io/kubernetes-history-inspector` のコンテナイメージはフォーク元のリポジトリからビルドされたもので、AKS 対応は含まれません。AKS で使う場合は、[このリポジトリから KHI をビルド](#azure-kubernetes-service-aks-で実行する場合)してください。

# Kubernetes History Inspector

Kubernetes History Inspector (KHI) は、Kubernetes クラスタのログ可視化ツールです。
大量のログをインタラクティブなタイムラインビューなどで可視化し、Kubernetes クラスタ内の複数のコンポーネントにまたがる複雑な問題のトラブルシューティングを強力にサポートします。

クラスタ内へのエージェント等のインストールの必要はなく、ログを読み込ませるだけで、トラブルシューティングに役立つ以下のログの可視化を提供します。

<table width="100%">
  <thead>
    <tr>
      <th width="50%" align="center">タイムラインビュー</th>
      <th width="50%" align="center">トポロジービュー</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td valign="top" align="center">
        <img alt="Timeline view" src="./docs/images/timeline.png" width="100%">
        <p align="left">監査ログ等から特定期間の複数リソースに対する変更、ステータス等の遷移をわかりやすくタイムライン、差分として表示。</p>
      </td>
      <td valign="top" align="center">
        <img alt="Topology view" src="./docs/images/topology-view.png" width="100%">
        <p align="left">kube-apiserverの監査ログから復元した特定タイミングのリソースの関係性をわかりやすく可視化。</p>
      </td>
    </tr>
  </tbody>
</table>

## 実行方法

最も手軽に試すには、メタデータサーバが利用可能な [Cloud Shell](https://shell.cloud.google.com) での実行がおすすめです（認証情報の事前設定が不要です）。

### Cloud Shell 環境での実行

1. [Cloud Shell](https://shell.cloud.google.com) を開きます。
2. 以下の `docker` コマンドを実行します:

   ```bash
   docker run -p 127.0.0.1:8080:8080 gcr.io/kubernetes-history-inspector/release:latest
   ```

3. ターミナル上のリンク `http://localhost:8080` をクリックして、KHI の使用を開始してください！

### メタデータサーバが利用できない環境（ローカル PC 環境等）で実行する場合

<details>

メタデータサーバが利用できない他の環境で KHI を実行する場合は、[アプリケーションのデフォルト認証情報](https://cloud.google.com/docs/authentication/provide-credentials-adc)をホストのファイルシステムからコンテナにマウントして認証できます。

#### Linux, MacOS or WSL 環境

```bash
gcloud auth application-default login
docker run \
 -p 127.0.0.1:8080:8080 \
 -v ~/.config/gcloud/application_default_credentials.json:/root/.config/gcloud/application_default_credentials.json:ro \
 gcr.io/kubernetes-history-inspector/release:latest
```

#### Windows PowerShell 環境

```bash
gcloud auth application-default login
docker run `
-p 127.0.0.1:8080:8080 `
-v $env:APPDATA\gcloud\application_default_credentials.json:/root/.config/gcloud/application_default_credentials.json:ro `
gcr.io/kubernetes-history-inspector/release:latest
```

</details>

### Azure Kubernetes Service (AKS) で実行する場合

AKS 対応は、このリポジトリからビルドした KHI でのみ使えます。ビルドには Go、Node.js、`make` が必要です（バージョンは[開発ガイド](/docs/ja/development-contribution/development-guide.md)を参照してください）。

```bash
git clone https://github.com/hikkie3110/khi_for_AKS.git
cd khi_for_AKS
make setup
make build
az login
./khi
```

`http://localhost:8080` を開き、新規インスペクションのダイアログで **Azure Kubernetes Service** を選択します。Log Analytics ワークスペース、権限、認証情報の準備は [Azure Kubernetes Service (AKS) で KHI を使う](/docs/ja/setup-guide/azure-kubernetes-service.md)を参照してください。

<details>
<summary>コンテナで実行する場合</summary>

Docker のビルドコンテキストにはフロントエンドのソースが含まれないため、イメージより先にフロントエンドをビルドします。イメージには Azure CLI が入っていないため、サービスプリンシパルを環境変数でコンテナに渡します。

```bash
make setup
make build-web
docker build -t khi-aks .
```

シークレットを書く前に、自分だけが読める `azure.env` を作ります。

```bash
(umask 077 && touch azure.env) && chmod 600 azure.env
```

次に、シークレットがシェルの履歴に残らないように、サービスプリンシパルはコマンドラインではなくテキストエディタで `azure.env` に書きます。

```text
AZURE_TENANT_ID=<テナント ID>
AZURE_CLIENT_ID=<クライアント ID>
AZURE_CLIENT_SECRET=<クライアントシークレット>
```

```bash
docker run -p 127.0.0.1:8080:8080 --env-file azure.env khi-aks
```

</details>

---

- CI/CD やアラート発生時などの自動化で Web サーバを起動せずに `.khi` ファイルを生成する場合は [Job モードガイド](/docs/ja/setup-guide/job-mode.md) を参照してください。
- コンテナイメージの種類（`latest-slim`）、MCP サーバ、Host ヘッダ検証、リモートストレージ等の設定は [サーバオプションとコンテナイメージガイド](/docs/ja/setup-guide/server-options.md) を参照してください。
- ソースコードから KHI をビルドする場合は [開発ガイド](/docs/ja/development-contribution/development-guide.md) を参照してください。
- 詳細は [Getting Started](/docs/en/tutorial/getting-started.md) を参照してください。

## サポートされている製品・環境

### Kubernetes クラスタ

- Google Cloud

  - [Google Kubernetes Engine](https://cloud.google.com/kubernetes-engine/docs/concepts/kubernetes-engine-overview)
  - [Managed Airflow (Cloud Composer)](https://cloud.google.com/composer/docs/composer-3/composer-overview)
  - [GKE on AWS](https://cloud.google.com/kubernetes-engine/multi-cloud/docs/aws/concepts/architecture)
  - [GKE on Azure](https://cloud.google.com/kubernetes-engine/multi-cloud/docs/azure/concepts/architecture)
  - [GDCV for Baremetal](https://cloud.google.com/kubernetes-engine/distributed-cloud/bare-metal/docs/concepts/about-bare-metal)
  - [GDCV for VMware](https://cloud.google.com/kubernetes-engine/distributed-cloud/vmware/docs/overview)

- Microsoft Azure（プレビュー）
  - [Azure Kubernetes Service](https://learn.microsoft.com/azure/aks/what-is-aks) ([セットアップガイド](/docs/ja/setup-guide/azure-kubernetes-service.md))

- その他環境
  - JSONlines 形式の kube-apiserver 監査ログ ([チュートリアル (OSS Kubernetesクラスタのログの可視化（Loki）)](/docs/ja/setup-guide/oss-kubernetes-clusters.md))

### ログバックエンド

- Google Cloud

  - Cloud Logging: Google Cloud 上のすべてのクラスタにおける主たるログソース
  - Cloud Asset Inventory: インスペクション開始前から存在するリソースの初期状態スナップショットを補完するための補助的データソース

- Microsoft Azure（プレビュー）
  - Azure Monitor Logs（Log Analytics ワークスペース）: AKS 監査ログ（`AKSAuditAdmin`、`AKSAudit`、`AzureDiagnostics`）、Kubernetes イベント（`KubeEvents`）、コンテナログ（`ContainerLogV2`）、ノードログ（`Syslog`）、AKS の管理操作（`AzureActivity`）
  - Azure Storage アカウント: 診断設定でエクスポートした AKS 監査ログ（ファイルアップロード）

- その他環境
  - ファイルによるログアップロード([チュートリアル (OSS Kubernetesクラスタのログの可視化（Loki）)](/docs/ja/setup-guide/oss-kubernetes-clusters.md))

### 動作環境

- Google Chrome（最新版）
- `docker` コマンド

> [!IMPORTANT]
> KHI は最新のGoogle Chromeでしかテストされていません。
> 他のブラウザでも動作する可能性はありますが、動作しない場合でもプロジェクトとしてサポートしていません。

## 環境ごとの設定

### Google Cloud

[Google Cloud 権限設定および認証・監査ログガイド](/docs/ja/setup-guide/google-cloud-permissions.md)を参照してください。

### Azure Kubernetes Service

[Azure Kubernetes Service (AKS) で KHI を使う](/docs/ja/setup-guide/azure-kubernetes-service.md)を参照してください。

### OSS Kubernetes

[OSS Kubernetesクラスタのログの可視化（Loki）](/docs/ja/setup-guide/oss-kubernetes-clusters.md)を参照してください。

## ユーザーガイド

詳細な使い方は[ユーザーガイド](/docs/ja/guide/00-introduction.md)をご参照ください。

## KHIプロジェクトへの貢献

プロジェクトへの貢献をご希望の場合は、[コントリビューションガイド](/docs/en/development-contribution/contributing.md) をお読みの上、[KHI開発環境のセットアップ](/docs/ja/development-contribution/development-guide.md)を実施してください。

## 免責事項

KHI は Google Cloud の公式製品ではございません。不具合のご報告や機能に関するご要望がございましたら、お手数ですがフォーク元リポジトリの[Github issues](https://github.com/GoogleCloudPlatform/khi/issues/new?template=Blank+issue)にご登録ください。可能な範囲で対応させていただきます。

Azure Kubernetes Service への対応は[このフォーク](https://github.com/hikkie3110/khi_for_AKS)で開発しているもので、Google と Microsoft のどちらも提供・サポートしていません。Azure の機能に関する不具合は、フォーク元ではなく[このリポジトリ](https://github.com/hikkie3110/khi_for_AKS/issues)にご報告ください。

> [!IMPORTANT]
> KHI のポートをインターネット向けに公開しないでください。
> KHI 自身は認証、認可の機能を提供しておらず、ローカルユーザからのみアクセスされることが想定されています。
