# Backend Work Log

Project: Pharmacy ERP + POS backend (SRS v2.0) — Go + PostgreSQL.

## Decisions
- Prisma is not used (Go Prisma client is immature; strict layering rules favor plain Go).
- Go stdlib only for now; PostgreSQL driver to be added in a later session.
- All code lives under `backend/`.

## Architecture (from SRS 5.8, 6.1, 9, 10, 12)
- Pattern: Modular Monolith + Layered Architecture.
- Layers (mandatory, no skipping):
  1. Routes — HTTP method + path + middleware + controller mapping only.
  2. Controllers — parse request, call ONE service, format response, handle errors.
  3. Services — business rules, transaction orchestration, cross-module calls (no HTTP request/response objects).
  4. Repositories — data access only (CRUD + queries, no business logic).
  5. Database — PostgreSQL + Row-Level Security.
- Rules: no controller->repository direct call; no service imports HTTP request/response objects; no circular module dependency.
- Module organization (by business capability, not technical layer): `src/modules/{master-data, sales, inventory, purchase, accounting, compliance, ai, notifications}`.
- Each module contains: module file, controller, service, repository, DTO, tests.

## 6-session plan
1. Foundation & base layers (this session)
2. Master Data
3. Inventory
4. POS + Sales
5. Purchase + Accounting
6. Cross-cutting (Notifications, Setup, Subscription, AI, Online OTC, compliance, hover notes)

## Session log
- Session 1 (completed): created `backend/`, `go.mod`, this log, base layer skeletons (router, controller, service, repository), module folder skeleton for all 8 modules (module, controller, service, repository, dto per module). `go build ./...` passes.
- Reusable upload/image helper added at `src/util/uploads/uploads.go` (Parse, IsImage, IsAudio, IsPDF, ImageSize for png/jpg).
- srs.md updated with new requirements: POS-13 (barcode scanner input), POS-14 (camera scan), INV-14 (label print), SAL-11 (final invoice print), ONL-08 (order invoice print).

- Session 2 (in progress): implemented Master Data module (src/modules/master-data): DTOs (Medicine, Customer, Supplier, ShelfLocation, DeviceToken), repository interfaces + in-memory implementations, service with business rules (search, Add New Medicine fallback, create helpers), controller handlers, and service tests. Seeded 3 sample medicines from BDDrugBank-like data.

- Tests added: src/util/uploads/uploads_test.go (Parse image, IsAudio, IsPDF, missing field) and src/modules/master-data/controller_test.go (AddNewMedicine handler).

- Test code moved to a dedicated `tests/` folder: `tests/master_data_test.go` (master-data service + controller tests) and `tests/uploads_test.go` (uploads tests). Old colocated test files removed.
