# What is this

Published here is MeidoSerialization CLI.

MeidoSerialization CLI is the command-line interface for the MeidoSerialization library.

It allows you to convert between COM3D2 MOD files and JSON format via the command line. It also supports single or batch conversions between `.tex` and images, `.nei` and `.csv`, as well as `.arc` archives and folders.

It also supports all asset files for KCES and KCES2, along with mutual conversions between them. For details, please visit the repository homepage.

JSON files converted by this tool can also be read by [COM3D2 MOD EDITOR V2](https://github.com/MeidoPromotionAssociation/COM3D2_MOD_EDITOR) and [KCES MOD EDITOR](https://github.com/MeidoPromotionAssociation/KCES_MOD_EDITOR).

If you are looking for an editor, please visit [https://github.com/MeidoPromotionAssociation/COM3D2_MOD_EDITOR](https://github.com/MeidoPromotionAssociation/COM3D2_MOD_EDITOR)

MeidoSerialization CLI now also supports gRPC and MCP protocols.

Simply send the following prompt to your AI agent to install and configure it:

```
Please install and configure MeidoSerialization MCP according to the following documentation:
https://github.com/MeidoPromotionAssociation/MeidoSerialization/blob/main/docs/ai-agent.md

After connecting, read meido://capabilities first, then follow the documentation to obtain the corresponding Schema, Guide, and editing skills.
```

Please ensure you have read the [CLI instructions](https://github.com/MeidoPromotionAssociation/MeidoSerialization/blob/main/docs/cli-document.md)

# Downloads

- `MeidoSerialization_linux_amd64` for Linux (amd64)
- `MeidoSerialization_linux_arm64` for Linux (arm64)
- `MeidoSerialization.exe` for Windows (amd64)


# What's Changed

{{CHANGES}}

# Incompatible Changes

Versions 2.0.0 and 2.2.0 contain numerous incompatible changes; please refer to the version information.

Version 2.4.0 renames the option that selects the output format of `convert2nei`. `--encoding` becomes `--format`, and its values become the game that will read the table: `auto`, `com3d2`, or `kces`. The old `--encoding shift-jis` and `--encoding utf-8` spellings are now rejected with an error, so update any script that still uses them. The generic `convert` command takes the same `--format` option.

Version 2.4.0 also makes a batch directory conversion exit with a non-zero status when any file fails, where earlier versions always exited 0. Review any script that relied on a zero exit code.

**Version 2.6.0 changed how MeidoSerialization stores and names standalone KCES and KCES2 Unity objects.**

- Each object must be a single `MSKCESO1` file with an embedded `ClassID` and TypeTree. If you have bare payloads with `.meta.json` or `.typetree.json` files, run `unpackAba` again on the original bundle. Use `convert2json` to regenerate editing JSON in the `kces-unity-native-object` format.
- `unpackAba` now writes names such as `body.material.mskces`, `title.font.mskces` and `toon.shader.mskces`. Unknown classes use `<name>.unknown.mskces`. You can still read and repack `MSKCESO1` files named `body.material` or `toon.shader`.
- Standalone Unity objects no longer use `.bytes`. Use `--type mskces` in CLI scripts. Game extensions such as `.tex`, `.mmesh`, `.menuassets` and `.model` stay unchanged, as do `maid_collider.bytes`, `*.ikcol.bytes` and dance `.bytes` files.
- gRPC removed `ArtifactInput.attachments` and `ArtifactResult.attachments`. gRPC and MCP now exchange a single file per object. The format ID remains `kces.bytes`.
- [What is the MSKCESO1 format?](https://github.com/MeidoPromotionAssociation/MeidoSerialization/blob/main/docs/native-unity-object.md#english)

<br>
<br>
<br>


# 这是什么

在这里发布的是 MeidoSerialization CLI

MeidoSerialization CLI 是 MeidoSerialization 库的命令行界面

它允许您使用命令行在 COM3D2 MOD 文件和 JSON 格式之间进行转换，也允许您在 .tex 和图片，或是在 .nei 和 .csv 之间，以及 .arc 和文件夹之间进行单个或批量转换。

它同时也支持 KCES 以及 KCES2 的所有资源文件，以及相互转换，详情请查看仓库主页。

由此工具转换的 JSON 文件也可以被 [COM3D2 MOD EDITOR V2](https://github.com/MeidoPromotionAssociation/COM3D2_MOD_EDITOR) 读取以及 [KCES MOD EDITOR](https://github.com/MeidoPromotionAssociation/KCES_MOD_EDITOR) 读取。

如果您在寻找编辑器，请访问 [https://github.com/MeidoPromotionAssociation/COM3D2_MOD_EDITOR](https://github.com/MeidoPromotionAssociation/COM3D2_MOD_EDITOR)

MeidoSerialization CLI 现在还提供 gRPC 以及 MCP 协议

把以下信息发送给你的 agent 即可安装和配置：

```
请按照以下文档安装并配置 MeidoSerialization MCP：
https://github.com/MeidoPromotionAssociation/MeidoSerialization/blob/main/docs/ai-agent.md

连接后先读取 meido://capabilities，再按文档获取对应的 Schema、Guide 和 editing skill。
```

请确保您已阅读[CLI 说明](https://github.com/MeidoPromotionAssociation/MeidoSerialization/blob/main/docs/cli-document.md)

# 下载

- `MeidoSerialization_linux_amd64` 对应 Linux 系统 amd64 架构
- `MeidoSerialization_linux_arm64` 对应 Linux 系统 arm64 架构
- `MeidoSerialization.exe` 对应 Windows 系统 amd64 架构


# 更改

{{CHANGES}}

# 不兼容更改

v2.0.0 以及 v2.2.0 含有大量不兼容更改，请查看该版本信息

v2.4.0 更改了 `convert2nei` 选择输出格式的参数：`--encoding` 改名为 `--format`，取值改为读取该表的游戏，即 `auto`、`com3d2`、`kces`。旧的 `--encoding shift-jis` 与 `--encoding utf-8` 写法现在会直接报错，请更新仍在使用的脚本。泛用 `convert` 命令接受同样的 `--format` 参数。

v2.4.0 还使目录批处理在任意文件失败时以非零状态退出，而以前的版本始终返回 0。请检查依赖零退出码的脚本。

**在 2.6.0 中更改了 KCES 和 KCES2 独立 Unity 对象的存储格式和命名规则。**

- 每个对象统一使用一个内嵌 `ClassID` 和 TypeTree 的 `MSKCESO1` 文件。若手头是裸载荷和配套的 `.meta.json` 或 `.typetree.json`，请用 `unpackAba` 重新解包原始资源包，再用 `convert2json` 生成 `kces-unity-native-object` 格式的编辑 JSON。
- `unpackAba` 生成的文件名形如 `body.material.mskces`、`title.font.mskces`、`toon.shader.mskces`，未知类型使用 `<name>.unknown.mskces`。已有的 `body.material`、`toon.shader` 等 `MSKCESO1` 文件仍可直接读取和回包。
- 独立 Unity 对象不再使用 `.bytes` 后缀。请在 CLI 脚本中用 `--type mskces` 筛选。游戏原有的 `.tex`、`.mmesh`、`.menuassets`、`.model` 等扩展名保持不变，`maid_collider.bytes`、`*.ikcol.bytes` 和舞蹈 `.bytes` 文件也保持原名。
- gRPC 移除了 `ArtifactInput.attachments` 和 `ArtifactResult.attachments`。gRPC 和 MCP 对每个对象只传输一个文件，格式 ID 仍为 `kces.bytes`。
- [MSKCESO1 格式是什么](https://github.com/MeidoPromotionAssociation/MeidoSerialization/blob/main/docs/native-unity-object.md#简体中文)


<br>
<br>
<br>


# これは何？

これはMeidoSerialization CLIです。

MeidoSerialization CLIは、MeidoSerializationライブラリのコマンドラインインターフェースです。

コマンドラインを使用して、COM3D2 MODファイルとJSON形式間の変換を行うことができます。また、.texファイルと画像ファイル間、.neiファイルと.csvファイル間、.arcファイルとフォルダ間の単一またはバッチ変換も可能です。

さらに、KCESおよびKCES2のすべてのリソースファイルと相互変換をサポートしています。詳細はリポジトリのホームページをご覧ください。

このツールで変換されたJSONファイルは、[COM3D2 MOD EDITOR V2](https://github.com/MeidoPromotionAssociation/COM3D2_MOD_EDITOR)および[KCES MOD EDITOR](https://github.com/MeidoPromotionAssociation/KCES_MOD_EDITOR)でも読み込むことができます。

エディタをお探しの場合は、[https://github.com/MeidoPromotionAssociation/COM3D2_MOD_EDITOR](https://github.com/MeidoPromotionAssociation/COM3D2_MOD_EDITOR)をご覧ください。

MeidoSerialization CLIは、gRPCとMCPプロトコルにも対応しました。

インストールと設定を行うには、以下の情報をエージェントに送信してください。

```
MeidoSerialization MCPのインストールと設定は、以下のドキュメントに従ってください。
https://github.com/MeidoPromotionAssociation/MeidoSerialization/blob/main/docs/ai-agent.md

接続後、まずmeido://capabilitiesを読み込み、ドキュメントに従って対応するスキーマ、ガイド、および編集スキルを取得してください。
```

[CLI ドキュメント](https://github.com/MeidoPromotionAssociation/MeidoSerialization/blob/main/docs/cli-document.md) を必ずお読みください。

# ダウンロード

- `MeidoSerialization_linux_amd64` は Linux システムの amd64 アーキテクチャに対応しています。
- `MeidoSerialization_linux_arm64` は Linux システムの arm64 アーキテクチャに対応しています。
- `MeidoSerialization.exe` は Windows システムの amd64 アーキテクチャに対応しています。

# 変更点

{{CHANGES}}

# 破壊的変更

バージョン2.0.0と2.2.0には、互換性のない変更点が多数含まれています。バージョン情報をご確認ください。

バージョン2.4.0では、`convert2nei` で出力形式を選択するオプションが変更されました。`--encoding` は `--format` になり、値はその表を読み込むゲーム、つまり `auto`、`com3d2`、`kces` になりました。従来の `--encoding shift-jis` と `--encoding utf-8` の書き方はエラーになるため、これらを使用しているスクリプトを更新してください。汎用 `convert` コマンドも同じ `--format` オプションを受け付けます。

バージョン2.4.0では、ディレクトリの一括変換でいずれかのファイルが失敗した場合に非ゼロのステータスで終了するようになりました。以前のバージョンは常に 0 で終了していました。終了コード 0 に依存しているスクリプトを確認してください。

**バージョン 2.6.0 では、KCES と KCES2 の単体 Unity オブジェクトの保存形式と命名規則を変更しました。**

- 各オブジェクトは `ClassID` と TypeTree を含む 1 つの `MSKCESO1` ファイルに保存します。生のペイロードと `.meta.json` または `.typetree.json` をお使いの場合は、元のバンドルを `unpackAba` で再展開し、`convert2json` で `kces-unity-native-object` 形式の編集用 JSON を再生成してください。
- `unpackAba` は `body.material.mskces`、`title.font.mskces`、`toon.shader.mskces` などの名前で出力します。未知の型には `<name>.unknown.mskces` を使います。既存の `body.material` や `toon.shader` などの `MSKCESO1` ファイルもそのまま読み込み、再パックできます。
- 単体 Unity オブジェクトには `.bytes` を使用しなくなりました。CLI スクリプトでは `--type mskces` で絞り込んでください。ゲーム固有の `.tex`、`.mmesh`、`.menuassets`、`.model` などの拡張子や、`maid_collider.bytes`、`*.ikcol.bytes`、ダンス用 `.bytes` のファイル名は変わりません。
- gRPC から `ArtifactInput.attachments` と `ArtifactResult.attachments` を削除しました。gRPC と MCP ではオブジェクトごとに 1 ファイルを送受信します。形式 ID は引き続き `kces.bytes` です。
- [MSKCESO1 形式とは](https://github.com/MeidoPromotionAssociation/MeidoSerialization/blob/main/docs/native-unity-object.md#日本語)


<br>
<br>
<br>


**Full Changelog**: {{COMPARE_URL}}
