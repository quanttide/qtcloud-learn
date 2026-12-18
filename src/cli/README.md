# qtcloud-learn CLI

量潮学习云命令行工具，对接 `qtcloud-learn/provider`。

领域模型对齐《量潮学习管理标准》（`docs/specification`）：核心模型 **Class / Enrollment / Learner / LearnArtifact**。

## 用法

```bash
cargo run -- --base-url https://api.quanttide.com/qtcloud-learn learner list
cargo run -- learner get <id>
```

## 许可

随仓库 [Apache-2.0](../../LICENSE)。
