# d4s
SRv6-DASH4SFC (Dashboard for Service Function Chaining) は，SRv6を用いたサービスファンクションチェイニング(SFC)を動的に制御・可視化するためのシステムです．  
このリポジトリには，フロントエンド(SvelteKit)，バックエンド(Go)，及びローカル開発/モック環境を統合的に管理するためのDocker Compose環境が含まれています．

## プロファイル概要
本プロジェクトでは，用途に合わせて`docker compose`の`--profile`オプションを切り替えることで，柔軟に環境を切り替えできます．

| プロファイル名 | 用途 | 起動する主なコンテナ |
| :--- | :--- | :--- |
| **`prod`** | **本番環境（推奨）**<br>自律制御を前提とした，最も軽量で堅牢な構成． | `ui` (Nginx統合), `api` (Goバイナリ) |
| **`full`** | **フル開発環境**<br>フロントエンドとバックエンドの両方を開発する際に使用． | `ui-full`, `api-full`, `nginx-full` |
| **`full-dummy`** | **フル開発環境（全ダミーデータ）**<br>外部システムに依存せず，すべての状態（ノード/リンク）をダミーデータでテスト． | `ui-full`, `api-all-dummy`, `nginx-full` |
| **`full-node-dummy`** | **フル開発環境（ノードのみダミー）**<br>ノード状態のみダミーを注入し，他は実環境と連携してテスト． | `ui-full`, `api-node-dummy`, `nginx-full` |
| **`mock`** | **UI開発用モック環境**<br>Prismを使用したOpenAPIベースのAPIモックサーバー．UIの開発に特化． | `mock-api`, `nginx-mock` |

## 起動方法

### 1. 本番環境
ビルド済みの静的ファイルと最適化されたバイナリを使用し，Nginxにルーティングを集約した本番向けの構成です．  
```bash
docker compose --profile prod up -d --build
```
### 2. 開発環境 (Development)
Svelteのホットリロードや，Goの `air` による自動再コンパイルが有効になります．用途に応じてプロファイルを指定してください．

```bash
# 通常のフル開発環境
docker compose --profile full up -d --build

# 外部依存をなくしたダミーデータ環境での起動
docker compose --profile full-dummy up -d --build
```
* **UIアクセス:** `http://localhost:5173`
* **APIアクセス (Nginx経由):** `http://localhost:8080/api/`

### 3. モック環境 (Mock)
バックエンドの実装を待たずに，OpenAPI仕様書 (`docs/openapi.yaml`) に基づくモックAPIを使用してUI開発を進める場合に使用します．

```bash
docker compose --profile mock up -d
```
* **APIアクセス (モック):** `http://localhost:8080/`

## 環境の停止・破棄

起動したプロファイルに合わせてコンテナを停止・削除します．ボリューム（`node_modules`など）を完全にクリーンアップしたい場合は `-v` を付与してください．

```bash
# 停止と削除
docker compose --profile <profile_name> down

# ボリュームごと完全に初期化する場合
docker compose --profile <profile_name> down -v
```

## アーキテクチャの特長

* **Zero-Touchな本番運用:** 本番 (`prod`) プロファイルでは，UIの配信とAPIへのリバースプロキシを単一のNginxコンテナに集約し，保守性と堅牢性を極限まで高めています．
* **エイリアスを利用した高度なルーティング:** `default` ネットワークの `aliases: - api` を活用することで，Nginxの設定ファイルを変更することなく，起動したプロファイルに応じてアクセス先（本物のGo API，ダミーAPI，モックAPI）をシームレスに切り替えます．
* **ホットリロード対応の設定管理:** バックエンド (`api`) は `config/config.yaml` の変更を監視し，再起動なしで自律的に内部状態（ポーリング間隔やトポロジー設定など）を更新・ブロードキャストします．
