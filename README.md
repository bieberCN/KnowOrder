# KnowOrder · 知序

> 基于开源知识库与 Agent 平台 [WeKnora](https://github.com/Tencent/WeKnora) 的校园学习 · 教学 · 教务协同平台。
> **学习有迹,教学有序。**

[![Base](https://img.shields.io/badge/Base-WeKnora%20v0.9.1-182B42)](#技术栈)
[![Vue](https://img.shields.io/badge/Vue-3-4FC08D)](#技术栈)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8)](#技术栈)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-ParadeDB-4169E1)](#技术栈)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED)](#技术栈)
[![License](https://img.shields.io/badge/License-MIT-blue)](#许可)

[English](README.en.md)

---

## 简介

KnowOrder 面向高校「学习 · 教学 · 教务」场景。它以 WeKnora 为底座,完整保留其原生能力(知识库、混合检索、Agent、对话、模型与权限体系),在此之上**只新增一层校园业务**,打通从组织建设到成绩发布的完整闭环:

> 教务建立组织 → 邀请师生 → 建课任教 → 排课 → 教师备课发布 → 学生学习提交 → 考核评阅 → 教务审核发布成绩

学生与教师同时保留完整日常 AI 能力(问答、写作、编程、个人知识库),不因校园身份被关闭。

---

## 功能特性

### 通用能力(所有角色)

| 模块 | 说明 |
|---|---|
| **AI 对话** | 日常问答、写作、编程、资料研究;支持多模型、知识库检索、文件引用 |
| **知序助理** | 校园场景智能体:认识使用者身份、可执行范围,可调用受控校园工具(查课表、查成绩等) |
| **知识库** | 个人、学院、专业、班级、课程五级资料库;原生解析、分块、标签、混合检索、来源引用 |

### 教务端 · 教学组织(九大模块)

| 模块 | 说明 |
|---|---|
| **院系与专业** | 建立学校组织树,批量导入学生名单 |
| **班级** | 行政班管理,挂靠院系与专业 |
| **课程** | 课程目录、学期开课、任教分配 |
| **排课** | 课程 × 教学班 × 教师 × 时间槽 × 教室,自动冲突校验 |
| **试卷** | 组卷、发布考试、答题与评阅(客观题服务端判分,主观题教师评阅) |
| **学分认定** | 课程总评、教务审核、学分台账 |
| **毕业设计管理** | 选题、开题、中期、答辩、成绩全流程 |
| **教师管理** | 教师档案、任教记录、邀请开通 |
| **邀请中心** | 院系级邀请码注册;学生凭码自助开通,无需人工审批 |

### 学生端 / 教师端

学生端与教师端是教务端数据的**按身份投影**——不新增数据,同一份数据按权限切片:

| 学生 | 教师 |
|---|---|
| 我的课表(排课投影) | 我的教学(任教课程、班级、名单) |
| 我的课程(课程资料) | 备课与资料(草稿 → 发布到课程空间) |
| 考试与成绩(本人答卷与已发布成绩) | 题库与考试(组卷、发布、评阅) |
| 我的学分(只读) | 成绩册(提交总评,待教务审核) |
| 毕业设计(选题、提交) | 毕业设计指导 |

### 空间模型

```
学院空间 ⊃ 专业空间 ⊃ 班级空间 + 个人空间
```

- 每个层级对应一个原生知识库(资源域),内容用原生标签分类;
- 学生属于哪个班级,即自动获得「学院库 + 专业库 + 班级库 + 个人库」的访问权;
- 权限是知识库级原生授权(硬边界),由成员关系自动换算,无需人工配置;
- **学校政策库**:全校师生只读,教师与教务可编辑。

### 成绩体系(双通道)

- **实时查询**:知序助理通过受控工具按登录身份查询成绩(仅本人数据);
- **自动归档**:成绩正式发布后,自动在本人知识库生成只读「成绩单」文档。

---

## 架构

| 层 | 职责 | 技术 |
|---|---|---|
| 前端 | 通用端 + 教务端 + 角色投影 | Vue 3 · TypeScript · TDesign · Vite |
| 校园业务服务 | 院系/班级/课程/排课/考核/成绩等业务关系 | Go · net/http · pgx · go-redis |
| 知识引擎(底座) | 知识库、解析、检索、Agent、会话、模型、权限 | WeKnora v0.9.1 |
| 数据 | 底座主库(内容) + 校园业务库(关系),映射打通 | PostgreSQL + ParadeDB · Redis |
| 模型 | 服务端统一模型接入(界面与回答以校园品牌呈现) | 远程对话模型 + 本地向量(Ollama + bge-m3) |
| 部署 | 容器化编排、网关与静态服务 | Docker Compose · Caddy · Nginx |

---

## 项目结构

```
KnowOrder/
├── weknora/          # WeKnora v0.9.1 底座(上游快照 + 校园改造)
│   └── frontend/     # 平台前端(通用端与教务端页面)
├── campus/           # 校园业务服务(Go)
│   ├── internal/campus/   # 业务 API、权限、数据模型
│   └── frontend/     # 校园前端(登录、教学空间页面)
├── weknora-custom/   # 产品与架构设计文档
├── deploy/           # 部署配置(Docker Compose / Caddy / Nginx)
├── scripts/          # 初始化与发布脚本
└── docs/             # 项目文档
```

---

## 快速开始

### 前置依赖

- Node.js ≥ 20、pnpm
- Go ≥ 1.26
- Docker & Docker Compose
- PostgreSQL ≥ 17(含 pgvector/ParadeDB 扩展)、Redis

### 构建前端

```bash
cd weknora/frontend
pnpm install
NODE_OPTIONS=--max-old-space-size=4096 pnpm build   # 产物在 dist/
```

### 构建校园服务

```bash
cd campus
go build ./...
```

### 部署

```bash
# 按 deploy/ 下的 Compose 编排启动底座与校园服务
docker compose up -d
```

> 模型接入:在服务端配置统一模型连接(对话 / 向量 / 重排),师生通过公共模型 ID 使用,密钥不落前端。

---

## 文档

- [产品设计](weknora-custom/PRODUCT.md) — 产品定位与功能设计
- [总体架构](weknora-custom/ARCHITECTURE.md) — 能力复用与架构边界
- [存储与图谱](weknora-custom/GRAPH-AND-STORAGE.md) — 原文件、数据库与图谱
- [实施计划](weknora-custom/IMPLEMENTATION.md) — 按上游代码结构拆分的任务
- [上游调研](weknora-custom/UPSTREAM-REVIEW.md) — 参考来源、版本与能力边界

---

## 许可

底座 [Tencent/WeKnora](https://github.com/Tencent/WeKnora) 按上游 MIT 许可,第三方声明保留于导入的上游目录;本项目自有部分许可由维护者另行确定。
