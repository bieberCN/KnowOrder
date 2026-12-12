# KnowOrder · 知序

> A campus learning, teaching, and academic-affairs platform built on the open-source knowledge & Agent platform [WeKnora](https://github.com/Tencent/WeKnora).
> **Every step of learning, visible; every order of teaching, in place.**

[![Base](https://img.shields.io/badge/Base-WeKnora%20v0.9.1-182B42)](#tech-stack)
[![Vue](https://img.shields.io/badge/Vue-3-4FC08D)](#tech-stack)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8)](#tech-stack)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-ParadeDB-4169E1)](#tech-stack)
[![Docker](https://img.shields.io/badge/Docker-Compose-2496ED)](#tech-stack)
[![License](https://img.shields.io/badge/License-MIT-blue)](#license)

[中文](README.md)

---

## Overview

KnowOrder serves the "learning · teaching · academic affairs" scenarios of universities. Built on WeKnora, it fully preserves the base platform's native capabilities (knowledge bases, hybrid retrieval, agents, chat, models, and permissions) and adds **a single campus-business layer** on top, closing the full loop from organization setup to grade release:

> Academic affairs builds the organization → invites faculty & students → creates courses & assignments → schedules classes → teachers prepare & publish materials → students learn & submit → assessments & grading → academic affairs reviews & releases grades.

Students and teachers keep their full everyday AI capabilities (Q&A, writing, coding, personal knowledge bases); campus identity never disables them.

---

## Features

### Universal capabilities (all roles)

| Module | Description |
|---|---|
| **AI Chat** | Everyday Q&A, writing, coding, research; multi-model, knowledge-base retrieval, file citation |
| **KnowOrder Assistant** | Campus-aware agent that understands the user's identity and permitted scope, with controlled campus tools (timetable, grades, etc.) |
| **Knowledge Bases** | Five-level libraries (personal, college, major, class, course); native parsing, chunking, tagging, hybrid retrieval, source citation |

### Academic-affairs console · Teaching Organization (9 modules)

| Module | Description |
|---|---|
| **Colleges & Majors** | Build the school organization tree; batch-import student rosters |
| **Classes** | Administrative class management under colleges and majors |
| **Courses** | Course catalog, term offerings, teaching assignments |
| **Scheduling** | Course × group × teacher × time slot × room, with automatic conflict checks |
| **Exams** | Paper authoring, publishing, attempts and grading (objective questions server-scored, subjective graded by teachers) |
| **Credit Recognition** | Course totals, academic-affairs review, credit ledger |
| **Thesis Management** | Topic selection, proposal, midterm, defense, and grade workflows |
| **Teacher Management** | Teacher profiles, teaching records, invitation onboarding |
| **Invitation Center** | College-level invite codes; students self-onboard without manual approval |

### Student & teacher portals

Student and teacher portals are **identity projections** of the academic-affairs data — no duplicated data, the same dataset sliced by permission:

| Student | Teacher |
|---|---|
| My timetable (scheduling projection) | My teaching (courses, classes, rosters) |
| My courses (course materials) | Materials (drafts → publish to course space) |
| Exams & grades (own attempts & released grades) | Question bank & exams (author, publish, grade) |
| My credits (read-only) | Gradebook (submit totals, pending review) |
| Thesis (topic selection, submissions) | Thesis supervision |

### Space model

```
College space ⊃ Major space ⊃ Class space + Personal space
```

- Each level maps to a native knowledge base (resource domain); content is classified with native tags;
- A student's class membership automatically grants access to the college, major, class, and personal libraries;
- Permissions are native, knowledge-base-level grants (hard boundaries), derived from membership automatically;
- **School policy library**: readable by everyone, editable by teachers and academic affairs.

### Grade system (dual channel)

- **Real-time query**: the KnowOrder Assistant queries grades via a controlled tool bound to the signed-in identity (own data only);
- **Auto-archive**: once grades are officially released, a read-only "transcript" document is generated in the student's personal library.

---

## Architecture

| Layer | Responsibility | Tech |
|---|---|---|
| Frontend | Universal portal + academic console + role projections | Vue 3 · TypeScript · TDesign · Vite |
| Campus service | Colleges, classes, courses, scheduling, assessments, grades | Go · net/http · pgx · go-redis |
| Knowledge engine (base) | Knowledge bases, parsing, retrieval, agents, sessions, models, permissions | WeKnora v0.9.1 |
| Data | Base DB (content) + campus DB (relations), joined by a mapping | PostgreSQL + ParadeDB · Redis |
| Models | Server-side unified model access (branded presentation) | Remote chat model + local embeddings (Ollama + bge-m3) |
| Deployment | Containerized orchestration, gateway, static serving | Docker Compose · Caddy · Nginx |

---

## Project structure

```
KnowOrder/
├── weknora/          # WeKnora v0.9.1 base (upstream snapshot + campus changes)
│   └── frontend/     # Platform frontend (universal & academic-console pages)
├── campus/           # Campus business service (Go)
│   ├── internal/campus/   # Business APIs, permissions, data models
│   └── frontend/     # Campus frontend (login, teaching-space pages)
├── weknora-custom/   # Product & architecture design docs
├── deploy/           # Deployment configs (Docker Compose / Caddy / Nginx)
├── scripts/          # Setup & release scripts
└── docs/             # Project documentation
```

---

## Quick start

### Prerequisites

- Node.js ≥ 20, pnpm
- Go ≥ 1.26
- Docker & Docker Compose
- PostgreSQL ≥ 17 (with pgvector/ParadeDB extension), Redis

### Build the frontend

```bash
cd weknora/frontend
pnpm install
NODE_OPTIONS=--max-old-space-size=4096 pnpm build   # output in dist/
```

### Build the campus service

```bash
cd campus
go build ./...
```

### Deploy

```bash
# Start the base platform and campus service with the Compose stacks under deploy/
docker compose up -d
```

> Model access: configure unified model connections (chat / embedding / rerank) server-side; students and teachers consume them through public model IDs — keys never reach the frontend.

---

## Documentation

- [Product design](weknora-custom/PRODUCT.md) — positioning and features
- [Architecture](weknora-custom/ARCHITECTURE.md) — capability reuse and boundaries
- [Storage & graph](weknora-custom/GRAPH-AND-STORAGE.md) — files, database, and graph
- [Implementation plan](weknora-custom/IMPLEMENTATION.md) — tasks split by upstream code structure
- [Upstream review](weknora-custom/UPSTREAM-REVIEW.md) — sources, versions, capability boundaries

---

## License

The base platform [Tencent/WeKnora](https://github.com/Tencent/WeKnora) remains under its upstream MIT license with third-party notices preserved in the imported upstream tree; the license for this project's own parts is to be decided by the maintainers.
