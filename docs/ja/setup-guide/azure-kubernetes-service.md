Language: [English](/docs/en/setup-guide/azure-kubernetes-service.md) | 日本語

# Azure Kubernetes Service (AKS) で KHI を使う

KHI は、Azure Monitor の Log Analytics ワークスペースから AKS の監査ログ、Kubernetes イベント、コンテナログ、ノードログ、Azure アクティビティログを読み込みます。また、Azure Storage アカウントにエクスポートした AKS 監査ログも読み込めます。読み込んだログは、GKE や OSS Kubernetes と同じパーサーでタイムラインに表示します。

> [!NOTE]
> AKS 対応はプレビューです。現在対応しているのは、監査ログ、Kubernetes イベント（`KubeEvents`）、コンテナログ（`ContainerLogV2`）、ノードログ（`Syslog`）、Azure アクティビティログ（`AzureActivity`）です。
> 公開されている KHI のコンテナイメージには AKS 対応が含まれていません。[Azure Kubernetes Service (AKS) で実行する場合](/README.ja.md#azure-kubernetes-service-aks-で実行する場合)の手順で、このリポジトリから KHI をビルドしてください。

| KHI の機能 | 取得元 | 初期状態 | 必要な準備 |
| --- | --- | --- | --- |
| Kubernetes Audit Logs | `AKSAuditAdmin`、`AKSAudit`、`AzureDiagnostics` | 有効 | [1](#1-aks-の監査ログを-log-analytics-ワークスペースに送る) |
| Kubernetes Event Logs | `KubeEvents` | 無効 | [2](#2-任意container-insights-で-kubernetes-イベントコンテナログノードログを収集する) |
| Kubernetes Container Logs | `ContainerLogV2` | 無効 | [2](#2-任意container-insights-で-kubernetes-イベントコンテナログノードログを収集する) |
| Kubernetes Node Logs | `Syslog` | 無効 | [2](#2-任意container-insights-で-kubernetes-イベントコンテナログノードログを収集する) |
| Azure Activity Logs | `AzureActivity` | 無効 | [3](#3-任意azure-アクティビティログをワークスペースに送る) |
| Azure Kubernetes Service Log Files（インスペクションタイプ） | ストレージアカウントの `PT1H.json` | - | [ストレージアカウントにエクスポートした監査ログを読み込む](#ストレージアカウントにエクスポートした監査ログを読み込む) |

## 1. AKS の監査ログを Log Analytics ワークスペースに送る

AKS クラスタに、`kube-audit-admin`（または `kube-audit`）を Log Analytics ワークスペースに送る診断設定を作成します。
送信先のテーブルに **リソース固有** を選ぶと、ログは `AKSAuditAdmin`（または `AKSAudit`）テーブルに保存されます。

```bash
az monitor diagnostic-settings create \
  --name khi-audit \
  --resource "$(az aks show -g <リソースグループ> -n <クラスタ名> --query id -o tsv)" \
  --workspace "<ワークスペースのリソース ID>" \
  --export-to-resource-specific true \
  --logs '[{"category":"kube-audit-admin","enabled":true}]'
```

| カテゴリ | テーブル（リソース固有） | テーブル（Azure 診断） | 内容 |
| --- | --- | --- | --- |
| `kube-audit-admin` | `AKSAuditAdmin` | `AzureDiagnostics` | `get` と `list` 以外のすべてのリクエスト。推奨。 |
| `kube-audit` | `AKSAudit` | `AzureDiagnostics` | すべてのリクエスト。ログ量がかなり多くなります。 |

Azure 診断モードにも対応していますが、大きなリクエストでは `log_s` 列が途中で切れることがあり、そのログは読み飛ばします。

## 2. （任意）Container insights で Kubernetes イベント、コンテナログ、ノードログを収集する

Kubernetes イベント、コンテナログ、ノードログは、[Container insights](https://learn.microsoft.com/azure/azure-monitor/containers/kubernetes-monitoring-enable) が同じワークスペースに書き込むテーブルから読み込みます。

```bash
az aks enable-addons -a monitoring -g <リソースグループ> -n <クラスタ名> \
  --workspace-resource-id "<ワークスペースのリソース ID>" \
  --enable-syslog
```

| KHI の機能 | テーブル | 注意点 |
| --- | --- | --- |
| Kubernetes Event Logs | `KubeEvents` | 初期状態は無効です。このテーブルは Container insights を有効にしたときだけ存在し、存在しないテーブルを照会するとインスペクション全体が失敗するためです。 |
| Kubernetes Container Logs | `ContainerLogV2` | ログ量が多いため、初期状態は無効です。**Namespaces (Container logs)** で名前空間を絞り込めます。ContainerLogV2 スキーマが必要です（新しいクラスタでは既定）。 |
| Kubernetes Node Logs | `Syslog` | 初期状態は無効です。`--enable-syslog` が必要です。ログはノードとプロセス（`kubelet`、`containerd` など）ごとに表示します。 |

Container insights は、既定では `Warning` のイベントだけを収集します。`Normal` のイベント（`Scheduled` や `ScalingReplicaSet` など）も含めるには、[エージェントの ConfigMap](https://learn.microsoft.com/azure/azure-monitor/containers/container-insights-data-collection-configmap) で `kube_events.normal_events_collect_enabled` を設定します。
**Kubernetes Event Logs** は、各イベントを対象オブジェクトのタイムラインに追加します。`KubeEvents` には API バージョンの列がないため、組み込み以外の種類（CRD など）のイベントは API バージョン `unknown` の下に表示します。

## 3. （任意）Azure アクティビティログをワークスペースに送る

**Azure Activity Logs** は、`AzureActivity` テーブルから、クラスタとエージェントプールの管理操作（作成、更新、スケール、アップグレード、削除など）を表示します。
サブスクリプションに、`Administrative` カテゴリを同じワークスペースに送る診断設定を作成します。

```bash
az monitor diagnostic-settings subscription create \
  --name khi-activity \
  --location <リージョン> \
  --workspace "<ワークスペースのリソース ID>" \
  --logs '[{"category":"Administrative","enabled":true}]'
```

テーブルは診断設定を作成した後にしか存在しないため、この機能の初期状態は無効です。存在しないテーブルを照会するとインスペクション全体が失敗します。
操作は `<リソースグループ>` > `<クラスタ>`（> `agentpools` > `<エージェントプール>`）の下に表示します。操作ごとに `<操作>-<相関 ID>` という名前のタイムラインを作り、開始と結果を表示します。
アクティビティログは作成と更新を区別しないため、成功した `write` 操作では、クラスタやエージェントプールを「存在する」状態として表示します。

## 4. 権限を付与する

KHI を実行する ID に、ワークスペースの **Log Analytics 閲覧者** ロール（または `Microsoft.OperationalInsights/workspaces/query/*/read` を含むロール）が必要です。

## 5. KHI に認証情報を渡す

KHI は [`DefaultAzureCredential`](https://learn.microsoft.com/azure/developer/go/sdk/authentication/credential-chains#defaultazurecredential-overview) を使います。環境変数、ワークロード ID、マネージド ID、Azure CLI、Azure Developer CLI の順に認証情報を探します。

- 手元のマシンで KHI のバイナリを実行する場合: `az login` を実行します。
- KHI のコンテナを実行する場合: サービスプリンシパルを環境変数で渡します。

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
docker run -p 127.0.0.1:8080:8080 --env-file azure.env <KHI のイメージ>
```

## 6. インスペクションを実行する

1. インスペクションタイプの選択画面で **Azure Kubernetes Service** を選びます。
2. パラメータを入力します。
   - **Log Analytics workspace ID**: ワークスペースの概要ページに表示されるワークスペース ID（GUID）。
   - **Cluster name or resource ID**: AKS のクラスタ名。ワークスペース内の同名クラスタを区別するときはリソース ID。
   - **Audit log table**: `AKSAuditAdmin`（既定）、`AKSAudit`、`AzureDiagnostics/kube-audit-admin`、`AzureDiagnostics/kube-audit` のいずれか。
   - **Namespaces (Container logs)**: Kubernetes Container Logs を有効にしたときだけ表示されます。空欄にするとすべての名前空間が対象です。
   - **End time** と **Duration**。
3. インスペクションを実行します。ワークスペースに送った KQL クエリは、インスペクションのクエリ一覧に表示されます。

## ストレージアカウントにエクスポートした監査ログを読み込む

診断設定で Azure Storage アカウントに保存した監査ログも読み込めます。このモードでは、KHI に Azure の認証情報は不要です。

1. AKS クラスタに、`kube-audit-admin`（または `kube-audit`）をストレージアカウントに送る診断設定を作成します。

   ```bash
   az monitor diagnostic-settings create \
     --name khi-audit-archive \
     --resource "$(az aks show -g <リソースグループ> -n <クラスタ名> --query id -o tsv)" \
     --storage-account "<ストレージアカウントのリソース ID>" \
     --logs '[{"category":"kube-audit-admin","enabled":true}]'
   ```

2. `insights-logs-kube-audit-admin`（または `insights-logs-kube-audit`）コンテナから、対象期間の BLOB をダウンロードします。各 BLOB には1時間分のログが `resourceId=.../y=<年>/m=<月>/d=<日>/h=<時>/m=00/PT1H.json` として保存されています。

   ```bash
   az storage blob download-batch --account-name <ストレージアカウント> --source insights-logs-kube-audit-admin \
     --destination ./aks-audit --auth-mode login \
     --pattern 'resourceId=/SUBSCRIPTIONS/<サブスクリプション ID>/RESOURCEGROUPS/<リソースグループ>/PROVIDERS/MICROSOFT.CONTAINERSERVICE/MANAGEDCLUSTERS/<クラスタ名>/y=2026/m=01/d=10/h=0[3-5]/*'
   find ./aks-audit -name PT1H.json | sort | xargs cat > aks-audit.json
   ```

3. インスペクションタイプの選択画面で **Azure Kubernetes Service Log Files** を選び、ファイルをアップロードします。KHI はファイル内のクラスタを区別しないため、ファイルには1つのクラスタのログだけを含めてください。複数のクラスタのログが含まれるとアップロードを拒否します。BLOB 名と同じく、パターン内のリソース ID は大文字です。

KHI は、JSON Lines 形式のレコード（`properties.log` に監査イベントが入っています）、それより古い `{"records": [...]}` 形式、生の kube-apiserver 監査イベントを読み込めます。他のカテゴリのレコードと、途中で切れた監査イベントは読み飛ばします。
