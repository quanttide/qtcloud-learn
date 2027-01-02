# CHANGELOG

所有显著变更都将记录在此文件中。

格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/)。

---

## [Unreleased]

- 预发布部署触发收紧为 rc（tag 含 `-rc.`）：`.github/workflows/deploy-*.yml` 只有正式 release 与 rc 预发布才部署（rc 预发布 → staging，正式 release → prod）；alpha/beta 预发布不再部署云上
