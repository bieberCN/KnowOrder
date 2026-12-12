# KnowOrder · 知序

> 基于开源知识库与 Agent 平台 [WeKnora](https://github.com/Tencent/WeKnora) 的校园学习 · 教学 · 教务协同平台。
> **学习有迹,教学有序。**

[![Base](https://img.shields.io/badge/Base-WeKnora%20v0.9.1-182B42)](#技术栈)
[![Vue](https://img.shields.io/badge/Vue-3-4FC08D)](#技术栈)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8)](#技术栈)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-ParadeDB-4169E1)](#技术栈)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED)](#技术栈)
[![License](https://img.shields.io/badge/License-MIT-blue)](#许可)

---

## 简介

KnowOrder 以 WeKnora 为底座,完整保留其原生能力(知识库、检索、Agent、对话、模型、权限),在此之上叠加一层**校园业务**,打通从组织建设到成绩发布的完整闭环:

> 教务建立组织 → 邀请师生 → 建课任教 → 排课 → 教师备课发布 → 学生学习提交 → 考核评阅 → 教务审核发布成绩

学生与教师同时保留完整日常 AI 能力,不因校园身份被关闭。

---

## 功能

### 通用能力(所有角色)

- **AI 对话** — 日常问答、写作、编程、资料研究
- **知序助理** — 校园场景智能体,认识使用者身份与可执行范围
- **知识库** — 个人、学院、专业、班级、课程分层资料库

### 教务端 · 教学组织

院系与专业 → 班级 → 课程 → 排课 → 试卷 → 学分认定 → 毕业设计管理 → 教师管理 → 邀请中心

### 学生端 / 教师端

学生端与教师端是教务端数据的**按身份投影**,零重复建设:

| 学生 | 教师 |
|---|---|
| 我的课表 · 我的课程 · 考试与成绩 · 我的学分 · 毕业设计 | 我的教学 · 备课与资料 · 题库与考试 · 成绩册 · 毕业设计指导 |

### 空间模型

```
学院空间 ⊃ 专业空间 ⊃ 班级空间 + 个人空间
```

学生属于哪个班级,即自动获得「学院库 + 专业库 + 班级库 + 个人库」的访问权;另有全校只读的**学校政策库**。

---

## 技术栈

| 层 | 技术 |
|---|---|
| 前端 | Vue 3 · TypeScript · TDesign · Vite |
| 后端 | Go · net/http · pgx · go-redis |
| 数据 | PostgreSQL + ParadeDB · Redis |
| AI | WeKnora Agent 体系 · 服务端统一模型接入 · 本地向量(Ollama + bge-m3) |
| 部署 | Docker Compose · Caddy · Nginx |

---

## 项目结构

```
KnowOrder/
├── weknora/          # WeKnora v0.9.1 底座(上游快照 + 校园改造)
├── campus/           # 校园业务服务(Go)
│   ├── internal/campus/
│   └── frontend/     # 校园前端(教学空间页面)
├── weknora-custom/   # 产品与架构设计文档
├── deploy/           # 部署配置(Compose / Caddy / Nginx)
└── scripts/          # 初始化与发布脚本
```

---

## 许可

底座 [Tencent/WeKnora](https://github.com/Tencent/WeKnora) 按上游 MIT 许可,第三方声明保留于导入的上游目录;本项目自有部分许可由维护者另行确定。
