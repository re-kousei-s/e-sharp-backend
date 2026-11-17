# CONTRIBUTING

開発を行う、参加するための手順やルール。

## 開発環境構築

### 構成

Dev Containersを用いてDockerコンテナ上に開発環境を隔離する。
コンテナは、

- コーディングを中心に実際の作業を行うコンテナ
- Go EchoをAirを使ったホットリロードするコンテナ
  <!-- - 永続化を担当するDB（ぽすぐれ？） -->
  <!-- - Pythonを用いた解析用のBCを記述するコンテナ -->

がある。

構成図も示す。

```mermaid
flowchart LR
    subgraph host["ホスト"]
        subgraph repo["リポジトリ（myproject/）"]
          repoAll[リポジトリ全体<br>`./`]
          srvDir1[サービスのコードや設定<br>`./backend`]
          srvDir2[サービスのコードや設定<br>`./database`]
        end
    end

    subgraph dockerComposePJ["Docker Composeプロジェクト"]
        subgraph namedVolumes[名前付きボリューム]
          namedVolume1[(名前付きボリューム<br>（backend用）)]
          namedVolume2[(名前付きボリューム<br>（database用）)]
        end

        subgraph containers[Containers]
            devcontainer[devcontainer srv]
            srvCon1[開発用ホットリロードサーバのコンテナ、<br>例えばバックエンド]
            srvCon2[開発用ホットリロードサーバのコンテナ、<br>例えばDB]
        end

        network((dev-netネットワーク))
    end

    %% コードのバインドマウント
    repoAll -.->|"バインドマウント<br>（./:/workspaces）"| devcontainer
    srvDir1 -.->|"バインドマウント<br>（./backend:/app）"| srvCon1
    srvDir2 -.->|"バインドマウント<br>（./database/...:/etc/postgresq/...:ro"| srvCon2

    %% ネットワーク
    devcontainer --- network
    srvCon1 --- network
    srvCon2 --- network

    %% 名前付きボリューム
    namedVolume1 --- devcontainer
    namedVolume1 --- srvCon1
    namedVolume2 --- devcontainer
    namedVolume2 --- srvCon2

    %% 位置調整
    repoAll ~~~ namedVolume1
    devcontainer ~~~ srvCon1
    srvCon1 ~~~ srvCon2
```

### 前提

必要なツールは、

- git
- Dev Containers: CLIでも良いが、拡張機能としているサポートしているエディタ・IDEが楽。（以降VSCodeでの[Dev Containers拡張](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers)を前提とする。）
- Dockerコンテナが扱える仮想化プラットフォーム: DockerやOrbStackなど。
- （任意）[Taskfile](https://taskfile.dev/docs/installation)
- （任意）[SSH Agent](../docs/ssh-agent.md)

### セットアップ手順

コマンドはシェルを想定。
Windowsの場合はgit-bashを使うか適宜読み替える。

#### リポジトリ調整

```bash
# 取得
git clone git@github.com:re-kousei-s/e-sharp-backend.git
cd e-sharp-backend

# 環境変数設定
cp .env.example .env
# コピー後、値を`.env.example`の各値の説明に従って調整
```

<!-- TODO: マイグレーションなどはDBのコードができてから -->

#### DevContainerの起動

- コマンドパレット: `>Dev COntainers: Reopen in Container`）。
- CLIで起動。

#### 動作確認

```bash
curl http://localhost:<BACKEND_PORT>/healthcheck TODO:
```

またはブラウザで`localhost:<BACKEND_PORT>`にアクセス。

### よく使うコマンド

[`Taskfile.yml`](../Taskfile.yml)に記載。

### DevContainerに関して

compose.yamlを用いたDevContainerでツールを揃えることを想定しているが、ローカルで開発しても構わない。

[リポジトリに対する個人設定の扱い](../docs/リポジトリに対する個人設定の扱い.md)

## コミット規約

[Conventional Commits](https://www.conventionalcommits.org/ja/v1.0.0/)を想定。

簡易説明。

- コミットの書き方: `type: comment`

- よくつかうtype
  - feat: 機能追加
  - fix: バグ修正
  - build: ビルド設定変更
  - docs: ドキュメント変更
  - chore: その他
- CCには含まれていないが使いがちなtype
  - wip: 作業途中

## ブランチ戦略

Issue駆動を想定。

簡易説明。

1. Issueを作成する。
2. ブランチを切る。
3. Issueに紐づくPRを出す。
4. 作業をして適宜「commit・push・PR上で議論」する。
5. 作業が一旦完了したら、PRを清書する。
6. レビューを行う。
7. 問題なければmerge（コンフリクト対処はここ）する、問題あれば4に戻る。

TODO: IssueやPRのテンプレ欲しい
