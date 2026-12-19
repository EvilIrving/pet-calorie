<p align="center">
  <img src="assets/banner.png" alt="Pet Calorie" width="100%">
</p>

# Pet Calorie（宠物热量与减重）

[English](README.md) · **简体中文** · [官网](https://evilirving.github.io/pet-calorie/) · [版本下载](https://github.com/EvilIrving/pet-calorie/releases/latest)

面向猫狗家庭喂养与稳妥减重的本地离线工具，支持 macOS、Windows、Linux 与网页，帮你算清每天该喂多少克并记录体重变化。

> **家庭使用范围与兽医指导**：Pet Calorie 用于家庭日常喂食估算与体重记录，不能替代兽医诊断和治疗。如果宠物处于 BCS 7–9 分、已有基础疾病、幼龄、妊娠或哺乳期，或需要严格限热，由兽医制定并跟进方案。

## 主要功能

| 模块 | 内容 |
|------|------|
| **宠物档案** | 在同一应用里管理多只猫狗，记录当前体重与目标体重（支持 `kg` / `lb` 换算）、生命阶段、绝育状态、日常活动量以及 1–9 分 BCS 体况评估 |
| **热量计算** | 支持纯干粮、纯湿粮与干湿混合喂养；既可直接填写 `kcal/kg`，也能根据包装袋上的蛋白、脂肪、灰分、纤维与水分反算热量密度，并按每只宠物收藏常用猫粮/狗粮 |
| **减重计划** | 按每周 **0.5–1.0%** 的稳妥减重节奏给出每日干湿粮建议克数、进度条与今日喂食记录，并可导出 **A4 打印版冰箱表** 或 Markdown 文档 |
| **体重记录** | 用平滑体重趋势图对比实测体重、每周参考线与目标线；每天保留一条记录，同日重填自动更新，历史记录可随时修改或删除 |
| **本地私密** | 内置中英双语、`kg` / `lb` 与浅色/深色主题切换，全部档案与记录只保存在你的设备上，无需账号 |

## 计算口径

所有每日热量与减重估算采用 PNA、AAHA、AAFCO、APOP 与 WSAVA 公开营养公式：

- **静息能量 RER**：`70 × 体重(kg)^0.75`（猫狗通用）
- **维持能量 MER**：`RER × 生命阶段系数 × 活动系数`
  - 猫：幼猫 `2.0`、成年已绝育 `1.2`、成年未绝育 `1.4`、老年 `1.1`
  - 狗：幼犬 `2.0`、成年已绝育 `1.6`、成年未绝育 `1.8`、老年 `1.4`
  - 活动系数：低 `1.0`、中 `1.2`、高 `1.4`
- **包装袋成分反算（AAFCO）**：`NFE = max(0, 100 - 蛋白 - 脂肪 - 灰分 - 纤维 - 水分)`，`kcal/100g = 3.5 × 蛋白 + 8.5 × 脂肪 + 3.5 × NFE`，`kcal/kg = kcal/100g × 10`
- **稳妥减重速率**：固定每周 `0.5–1.0%`（按 `7,700 kcal/kg` 换算每日热量缺口）；第 1 周以起始体重为参考，第 2 周起以上一计划周的称重均值为参考

## 下载使用

前往 [GitHub Releases](https://github.com/EvilIrving/pet-calorie/releases/latest) 获取 macOS、Windows 与 Linux 最新安装包，或打开 [Pet Calorie 官网](https://evilirving.github.io/pet-calorie/) 查看功能介绍与隐私说明。

## 从源码构建

如需了解目录结构、编译命令、命令行用法与完整营养学文献，请参阅 [`ARCHITECTURE.md`](ARCHITECTURE.md) 与 [`docs/SPEC.md`](docs/SPEC.md)。本项目基于 [MIT 协议](LICENSE)开源。
