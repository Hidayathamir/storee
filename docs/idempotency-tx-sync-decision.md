# Idempotency same-tx sync decision — storee

Status: design only. No code in this change. Branch: `sync/idempotency-tx-storee`, base `c940b01`.
Source of truth: template (`/home/hidayat/Downloads/golang-clean-architecture`, main `32ebda1`) commits
`f2792fa` (fix) + `54640af` (e2e consumer-group scoping) and its `docs/idempotency-tx-decision.md`.
Target: storee worktree `/tmp/opencode/wt-idem-storee` (module `github.com/Hidayathamir/storee`, `go.mod:1`).
Every template import path needs the module swap; "port-verbatim" below means verbatim after that swap.

## 1. Handler classification (storee `route_messaging.go`, verified in full)

The whole route file is 43 lines with exactly four `wg.Go` blocks. There are no batch routes, no
unwrapped routes, and no Elasticsearch-sync route. All four handlers already use
`IdempotencyHandlerSingle` today.

| # | Route site | Handler → usecase | Class | New wrapper | Why |
|---|---|---|---|---|---|
| 1 | `route_messaging.go:19-20` `EmailVerificationSend` (`email.verification.send`, `pkg/constant/consumergroup/consumergroup.go:4`) | `EmailConsumer.SendVerificationEmail` (`email_consumer.go:25`) → `userusecase.SendEmailVerification` (`user_usecase_impl.go:282`) → `EmailSender.SendVerificationEmail` (`user_usecase_impl.go:292`, SMTP) | External-only | `IdempotencyHandlerSinglePostInsert` | No DB write in the impl (`user_usecase_impl.go:282-298` only validates, converts, sends). Cannot join a tx. |
| 2 | `route_messaging.go:26-27` `EmailVerificationSendRetry` (`...send.retry`, `consumergroup.go:5`) | Same method as #1 | External-only | `IdempotencyHandlerSinglePostInsert` | Same reasoning; retry group dedupes under its own group scope. |
| 3 | `route_messaging.go:33-34` `OrderStatusSend` (`order.status.send`, `consumergroup.go:6`) | `OrderStatusConsumer.SendOrderStatus` (`order_status_consumer.go:25`) → `notificationusecase.Record` (`order_status_consumer.go:36`) | DB-write | `IdempotencyHandlerSingle` (now tx-backed via `RunDedupeTx`) | `Record` performs one DB INSERT (§3). |
| 4 | `route_messaging.go:40-41` `OrderStatusSendRetry` (`order.status.send.retry`, `consumergroup.go:7`) | Same method as #3 | DB-write | `IdempotencyHandlerSingle` (tx-backed) | Same reasoning. |

Claims check against the task brief:

- "No batch handlers" — **TRUE for routes.** Only `ConsumeEventSingle`/`ConsumeEventRetry` are called
  (`route_messaging.go:20,27,34,41`). Note the trap: `ConsumeEventBatch`/`ConsumeEventBatchWithClient`
  exist in `internal/inbound/messaging/consumer.go:193,201` and `IdempotencyHandlerBatch` exists in
  `idempotency.go:69`, but neither is wired in the route file. See §4.
- "No allowlisted ES sync" — **TRUE for routes, misleading in `checkrules`.** `scripts/checkrules/main.go:598-601`
  still lists `ImageUploadedSyncSearch`/`ImageUploadedSyncSearchRetry` as allowlisted, but no such consumer
  exists in the route file. Dead inherited entries; harmless, flagged in §7.
- Email external-only → PostInsert, OrderStatus DB-write → same-tx: **both claims verified correct.**

## 2. Per-file port / adapt / skip table (`f2792fa` 26 files + `54640af`)

Storee counterpart = path existence in `/tmp/opencode/wt-idem-storee` at base `c940b01`.

| # | Template file (`f2792fa` unless noted) | Storee counterpart | Verdict | How / why |
|---|---|---|---|---|
| 1 | `docs/idempotency-tx-decision.md` (A, 535 lines) | Absent (`docs/` has no such file) | Adapt (replace) | Do not copy. This doc is the storee equivalent; the template doc's §2/§5 describe template-only handlers (image/notif/fan-out/S3) that do not exist here. |
| 2 | `internal/inbound/messaging/idempotency.go` (M) | Exists | **Adapt** | Port: `idempotencyMeta` helper, `IdempotencyHandlerSingle` → `RunDedupeTx`, new `IdempotencyHandlerSinglePostInsert`, delete `clearIdempotencyKey` (storee `idempotency.go:57-66`, sole `Delete` caller). **Deviate:** do not port the `IdempotencyHandlerBatch` rewrite — see §4. Template post-fix `Single`/`PostInsert` apply by content; storee pre-image is already nearly identical modulo import path. |
| 3 | `internal/inbound/messaging/idempotency_crash_test.go` (A) | Absent | Adapt | Port the panic-crash test (fake `RunDedupeTxFunc` commits only on nil `fn`), re-point group/key names. It proves wrapper redelivery-executes after panic; it does not prove real-PG atomicity (that is #12). Storee `callHandler` panic recovery exists at `consumer.go:43-51`, same as template. |
| 4 | `internal/inbound/messaging/idempotency_test.go` (M) | Exists (5 tests: lines 32, 66, 93, 110, 137) | **Adapt** | Rewrite to tx contract: handler error → no `Delete` call, redelivery executes; success → row kept, duplicate skips. Tests at `:32` and `:93` currently assert `DeleteFunc` behaviour (`DeleteFailureStillReturnsHandlerError` becomes meaningless — delete it). Batch tests at `:110,:137` are dropped with the Batch wrapper (§4). Mock has no `DeleteFunc` after regen (#6/#7) — any surviving reference fails compilation, which is the desired guard. |
| 5 | `internal/inbound/messaging/route/route_messaging.go` (M, 8 lines) | Exists (43 lines, §1) | **Adapt** | Template changes only two things: email → PostInsert, S3 cleanup → unwrapped. Port the email half (both groups, storee `:19,:26`). OrderStatus blocks (`:33,:40`) keep `IdempotencyHandlerSingle` unchanged — the tx behaviour comes from the wrapper/usecase swap, not the route. No S3 unwrapping (no such handler). |
| 6 | `internal/mock/MockRepositoryIdempotency.go` (M, −62 lines: `Delete` gone) | Exists (has `Delete` at `:95`) | Regenerate | Never port/hand-edit. `make generate` after repo interface change (#8). |
| 7 | `internal/mock/MockUsecaseIdempotency.go` (M, ±RunDedupeTx/Batch/Delete) | Exists (has `Delete` at `:88`) | Regenerate | `make generate` after usecase interface change (#13). Expected result differs from template: no `RunDedupeTxBatch` (§4). |
| 8 | `internal/outbound/repository/idempotency_repository.go` (M, −1) | Exists (`Delete` at `:15`) | Port-verbatim | Delete the `Delete` line only. `InsertIfNotExists` (takes `db *gorm.DB`, `:14`) is reused in-tx unchanged. |
| 9 | `internal/outbound/repository/idempotency_repository_impl.go` (M, −18) | Exists (`Delete` at `:35-48`) | Port-verbatim | Delete `Delete` impl; drop `column` import if it becomes unused (storee impl imports it only at `:8` for `Delete`; `InsertIfNotExists`/`DeleteOlderThan` do not use it — verify at apply time). |
| 10 | `internal/outbound/repository/idempotency_repository_mw_logger.go` (M, −18) | Exists (`Delete` at `:51`) | Port-verbatim | Delete the `Delete` decorator method. `InsertIfNotExists` decorator keeps `DBRetry` (`:31`) — see risk R1 (§7). |
| 11 | `internal/outbound/storage/s3_absent_key_probe_test.go` (A) | Absent (no such test; S3 client exists at `internal/outbound/storage/s3_client_impl.go`) | **Skip** | Its only purpose is gating the template S3-cleanup allowlist (template decision R6). Storee has no S3-cleanup consumer (§1), so there is nothing to allowlist and nothing to gate. |
| 12 | `internal/usecase/idempotencyusecase/idempotency_tx_integration_test.go` (A) | Absent | **Adapt** | Port structure (real Postgres, `PROBE_PG` gate at template `:28-30`, rollback-invisibility + success + duplicate legs). **Template fixtures will not compile in storee:** it writes `entity.Notification{UserID, ActorID, Type: NotificationTypeLike, ImageID}`; storee `Notification` (`internal/entity/notification_entity.go:9-18`) has only `ID, UserID, OrderID, Type, Title, Message, ReadAt, CreatedAt, UpdatedAt`. Rewrite the handler write as a storee notification (`UserID, OrderID, Type`) resolved via `ctxtx.DB(ctx, db)`. |
| 13 | `internal/usecase/idempotencyusecase/idempotency_usecase.go` (M) | Exists (iface `:14-18`: `InsertIfNotExists`, `Delete`, `DeleteOlderThan`) | **Adapt** | Port `Meta` struct + `RunDedupeTx` signature; remove `Delete` (`:16`). **Skip `RunDedupeTxBatch`** (§4) — template iface has it, storee will not. Keep `InsertIfNotExists` (PostInsert class + tests) and `DeleteOlderThan` (cleaner, `cmd/workeridempotencycleaner/main.go:61,68`). |
| 14 | `internal/usecase/idempotencyusecase/idempotency_usecase_impl.go` (M, +155) | Exists (`InsertIfNotExists:10`, `Delete:20-25`, `DeleteOlderThan:27`) | **Adapt** | Port `RunDedupeTx` (begin → defer-rollback → in-tx `InsertIfNotExists` via repo on `tx` → duplicate returns `(true,nil)` → `fn(txCtx)` → commit → `RunAfterCommitHooks`; begin/insert infra error → fail-open bare `fn(ctx)`) and `Meta.logFields`. Remove `Delete` impl. **Skip `RunDedupeTxBatch` + `runDedupeBatchBare`** (§4). Apply by content: template pre-image orders `Delete` before `DeleteOlderThan`, storee orders `InsertIfNotExists` first — a raw patch will fuzz; hand-apply hunks. |
| 15 | `internal/usecase/idempotencyusecase/idempotency_usecase_impl_test.go` (M, +286) | Exists (`Delete` tested at `:95,:106`) | **Adapt** | Port `RunDedupeTx` sqlmock contract tests (fn error → rollback attempted, second run executes fn; success → commit; duplicate → fn not run). Delete the two `Delete` tests. Sqlmock proves call order, not crash atomicity — keep that claim honest (template decision §7.5); real-PG proof is #12. |
| 16 | `internal/usecase/idempotencyusecase/idempotency_usecase_mw_logger.go` (M, +55) | Exists (`InsertIfNotExists:24`, `Delete:46-60`, `DeleteOlderThan:62`) | **Adapt** | Add `RunDedupeTx` decorator (span via `telemetry.Start`, `RecordError`, `logkit.LogMw`; **no `retrykit.`** — usecase decorators are exempt, and retrying inside the tx is wrong anyway). Remove `Delete` decorator (`:46-60`). Skip `RunDedupeTxBatch` decorator with #13/#14. |
| 17 | `internal/usecase/idempotencyusecase/idempotency_usecase_mw_logger_test.go` (M, +82) | Exists (`Delete` test at `:82`) | **Adapt** | Remove `TestIdempotencyUsecaseMwLogger_Delete` (`:82-104`); port template's `RunDedupeTx` mw-logger test. |
| 18 | `internal/usecase/imageusecase/celebrity_fanout_test.go` (M) | Absent (no `imageusecase` package in storee) | **Skip** | No image usecase, no fan-out, no per-follower savepoints in storee. |
| 19 | `internal/usecase/imageusecase/image_usecase_impl.go` (M: `ctxtx.DB` + savepoints) | Absent | **Skip** | Counterpart package does not exist. Its storee analogue is only `Record` (§3). |
| 20 | `internal/usecase/notifusecase/notif_usecase_impl.go` (M: `ctxtx.DB` + `Publish`→`AfterCommit`) | Absent under that name; analogue `internal/usecase/notificationusecase/notification_usecase_impl.go` exists | **Skip file, adapt concept** | Port only the `ctxtx.DB(ctx, u.DB)` resolution into `Record` (§3). The `Publish`→`AfterCommit` half is **N/A**: storee has no `NotificationPublisher.Publish` anywhere in the notification path (grep over `notificationusecase/`, `userusecase/`, `outbound/cache/` returns nothing). There is no post-commit hook to register. |
| 21 | `internal/usecase/notifusecase/notif_usecase_impl_test.go` (M, +76) | Absent under that name; analogue `notification_usecase_impl_test.go` exists (11 tests) | **Adapt (partial)** | Port only a tx-resolution assertion for `Record` (ctx with tx → repo receives tx db; ctx without → repo receives `u.DB`), if the template test shape allows. Publish-order assertions are N/A (no publish). All 11 existing storee `Record` tests must keep passing unchanged (bare-ctx fallback). |
| 22 | `internal/usecase/userusecase/user_usecase_impl.go` (M: `ctxtx.DB` in `reconcileFollowStats`) | Exists, but **no `reconcileFollowStats`** (grep: zero hits in storee `internal/`) | **Skip hunk** | The template hunk touches follow-stats batch reconciliation; storee userusecase has no such method and no follow-stats consumer. `SendEmailVerification` (`:282`) must stay untouched — it is the external-only class and joins no tx. |
| 23 | `pkg/ctx/ctxtx/ctxtx.go` (A, 102 lines) | Absent (`pkg/ctx/` contains only `ctxuserauth/`) | Port-verbatim | Pure `context`+`gorm` helper (`WithTx/DB/HasTx/AfterCommit/RunAfterCommitHooks/HookCount/TruncateHooks`); no template imports to swap beyond module path (it imports only stdlib+gorm). Storee precedent `pkg/ctx/ctxuserauth/ctxuserauth.go` confirms the pattern; layering is legal (usecases import `pkg/ctx/ctxtx`, inbound never imports it — inbound calls `RunDedupeTx` on the interface). `HookCount`/`TruncateHooks` are only used by the skipped fan-out savepoints, but porting the full file verbatim is simpler and harmless; Agent B may drop them if `check-rules` flags unused exports (it should not). |
| 24 | `pkg/ctx/ctxtx/ctxtx_test.go` (A, 96 lines) | Absent | Port-verbatim | Import swap only. |
| 25 | `scripts/checkrules/main.go` (M, +73: `checkTxScopedDB` + PostInsert name + S3 allowlist) | Exists (`checkConsumerIdempotency:619`, `isIdempotencyWrapperName:722-724`, allowlist `:598-601`) | **Adapt** | Port `checkTxScopedDB` + `funcSpan` functions, but with the storee-scoped method map (§5) — **not** the template map. Extend `isIdempotencyWrapperName` (`:722-724`) with `IdempotencyHandlerSinglePostInsert` (required or the email routes fail `checkConsumerIdempotency`). Do **not** port the two S3 allowlist entries (no such groups). If Batch wrapper is deleted (§4), also drop `IdempotencyHandlerBatch` from `isIdempotencyWrapperName` so a future unwrapped batch consumer cannot pass by naming a non-existent wrapper. |
| 26 | `test/e2etest/idempotency_tx_test.go` (A in `f2792fa`, M in `54640af`) | Absent (no `produceWithKey` helper in storee e2e; existing helpers: `helper_test.go:145,190` `ClearMessageIdempotency`) | **Adapt (rewrite)** | Template legs drive `image.liked` → `NotifyUserImageLiked`; storee has no such topic/consumer. Rewrite from scratch per §6 for `order.status.send`, and apply the `54640af` lesson (scope dedupe counts by `consumer_group`) from the first version. Agent B must first add a keyed-produce helper (template's `produceWithKey` shape) — storee e2e has none today. |

Net shape of the storee change: 2 new files (`ctxtx.go`, `ctxtx_test.go`) ported verbatim; 1 new test
adapted (#12); core idempotency files (#2, #8–#10, #13–#17, #25) adapted/ported; exactly one usecase
method converted (`Record`, §3); route change limited to the two email blocks (§1). Everything else in
`f2792fa` is template-domain code with no storee counterpart.

## 3. `Record` tx analysis (exact evidence)

`NotificationUsecaseImpl.Record` — `internal/usecase/notificationusecase/notification_usecase_impl.go:21-40`:

- Validates `dto.OrderStatusEvent` (`:22-26`; invalid → `WrapNonRetryable` + 400). Runs before any DB
  write; under `RunDedupeTx` this error rolls the tx back, so a poison event re-runs to DLQ instead of
  being dedupe-skipped. Correct.
- Builds `entity.Notification{UserID, OrderID, Type, Title, Message}` (`:29-35`; text mapping in
  `notificationText`, `:42-57`).
- **The one bare resolve: `:36` — `u.NotificationRepository.Create(ctx, u.DB, &item)`.** This is the
  only `u.DB` in `Record`, and the only line that must change:
  `Create(ctx, ctxtx.DB(ctx, u.DB), &item)`.
- No other DB calls, no `Publish`, no cache/messaging send, no transaction of its own in `Record`.
- Sole caller: `OrderStatusConsumer.SendOrderStatus` at `order_status_consumer.go:36` (plus the
  pass-through decorator `notification_usecase_mw_logger.go:28`). No HTTP caller invokes `Record`
  (grep for `.Record(ctx`: only these two sites), so the no-tx fallback in `ctxtx.DB` is only exercised
  by unit tests and the fail-open path — both keep today's autocommit behaviour. Safe.

Repository side needs **no change**:

- Interface already takes the db: `Create(ctx, db *gorm.DB, notification)` —
  `internal/outbound/repository/notification_repository.go:15`.
- Impl uses the passed db throughout: `notification_repository_impl.go:17-18`
  (`db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(notification)`), including
  the `RowsAffected == 0` fallback lookup `FindByUserOrderAndType(ctx, db, ...)` at `:26-32` — which
  therefore also joins the tx. Good: no split-brain reads inside `Create`.
- Caveat to verify (Agent B): `OnConflict{DoNothing: true}` with no target columns only dedupes if a
  matching unique index exists. The notifications migration
  (`db/migrations/20261212140000_create_table_notifications.sql:15,17`) shows non-unique indexes
  `idx_notifications_user_created` / `idx_notifications_user_unread` in grep output. If no unique
  `(user_id, order_id, type)` index exists, the fallback at `:26-32` never fires and a redelivered
  duplicate inserts a second row — but that is pre-existing behaviour, unchanged by this sync, and the
  tx dedupe row (PK `(idempotency_key, consumer_group)`, `internal/entity/message_idempotency.go:10-11`)
  is what actually prevents re-execution. Do not expand scope to fix the index here; flag it (§7 Q3).

Explicitly **not** converted (HTTP paths, keep bare `u.DB`): `List` (`:81,:90`), `UnreadCount` (`:118`),
`MarkRead` (`:133`), `MarkAllRead` (`:149`) in the same impl file. `checkTxScopedDB` must scope to
`Record` only (§5), or these would false-positive.

Constraint compliance: `notification_usecase_impl.go` imports only converter/dto/entity/errkit/
pagination/validatorkit (`:8-13`) — no order/payment/stock code. The `Record` conversion touches none of
the `37c200a` order-cancel/stock logic (that commit's messaging surface is the `OrderStatusEvent`
payload statuses `paid|shipped|completed|cancelled`, `internal/dto/notification_dto.go:17-22`, which
`Record` already handles). No order usecase file changes.

## 4. Batch decision: SKIP `RunDedupeTxBatch`; DELETE the dead Batch wrapper

Decision: **do not port `RunDedupeTxBatch`/`runDedupeBatchBare` or the template `IdempotencyHandlerBatch`
rewrite. Instead delete storee's `IdempotencyHandlerBatch` (`idempotency.go:69-116`) and its two tests
(`idempotency_test.go:110,137`).**

Justification:

1. Zero batch consumers: route file calls only Single/Retry loops (§1). The template needs batch because
   it has count-reconciliation batch handlers (`BatchUpdateImageLikeCount` etc.); storee has none —
   verified by full read of `route_messaging.go` and grep for `ConsumeEventBatch` outside
   `consumer.go` itself/tests (no route hits).
2. The existing storee Batch wrapper is dead code whose only caller is its own tests, and it depends on
   `clearIdempotencyKey`/`Delete` (storee `idempotency.go:104-115`), which this change removes. Keeping
   it means either porting the tx-batch machinery for nobody, or leaving a broken Delete-dependent path.
3. `checkrules` impact is one token: remove `IdempotencyHandlerBatch` from `isIdempotencyWrapperName`
   (`scripts/checkrules/main.go:723`) when deleting the wrapper, and add `IdempotencyHandlerSinglePostInsert`
   in the same edit (#25). `ConsumeEventBatch` in `consumer.go:193` stays (loop infrastructure, tested by
   `consumer_publish_failure_test.go:225,243,271`); only the dedupe wrapper goes.

Accepted cost: parity deviation from template. If a future storee batch consumer is added, Agent B then
ports `RunDedupeTxBatch` + wrapper + checkrules name together (template `f2792fa` is the reference).
Recorded as open question Q1 (§7) in case the owner prefers parity-port anyway.

## 5. `checkTxScopedDB` scope for storee

Port the template functions (`checkTxScopedDB`, `funcSpan`, `txScopedDBMethods` var, and the
`violations = append(..., checkTxScopedDB()...)` registration) with this map — the **only** entry:

```go
var txScopedDBMethods = map[string][]string{
    "internal/usecase/notificationusecase/notification_usecase_impl.go": {"Record"},
}
```

Template's six entries do not transfer: `notifusecase/createAndPush`, `notifusecase/SyncMentions`,
`imageusecase/NotifyFollowerOnUpload`, `imageusecase/reconcileLikeCount`,
`imageusecase/BatchUpdateImageCommentCount`, `userusecase/reconcileFollowStats` — none of these
methods exist in storee (packages `notifusecase`/`imageusecase` absent; `reconcileFollowStats` grep-zero).
Copying the template map verbatim would make `checkTxScopedDB` fail with "method not found" on three
missing files. The storee one-entry map bans bare `u.DB` inside `Record` only:
`notification_usecase_impl.go:21-40`, i.e. precisely line `:36` today. `funcSpan` matches
`") Record("` against `func (u *NotificationUsecaseImpl) Record(` — works. Other methods in the same
file (`List` etc., §3) are outside the span and unaffected.

## 6. E2E plan (both consumer groups)

The `54640af` lesson, applied from the start: dedupe assertions must filter by `consumer_group`.
Storee groups (`consumergroup.go:4-7`): `email.verification.send` (+`.retry`), `order.status.send`
(+`.retry`). PK is `(idempotency_key, consumer_group)` (`message_idempotency.go:10-11`), so each group
has its own dedupe scope; an unscoped key count can pass/fail for the wrong group's row.

Prerequisite: add a keyed-produce helper to storee e2e (today only `ClearMessageIdempotency`,
`test/e2etest/helper_test.go:190-191`, exists). Mirror template's `produceWithKey(t, topic, payload, key)`
shape: marshal payload, produce with `x-idempotency-key: <key>` header.

**Leg A — `order.status.send` (primary group; the tx-class proof).** Adapt template's two-leg shape:

1. Failing delivery rolls back: produce `OrderStatusEvent{UserID: <real user>, OrderID: <id>,
   Status: "bogus"}` — wait, `Status` is `validate:"required,oneof=paid shipped completed cancelled"`
   (`notification_dto.go:20`), and invalid status is non-retryable (`notification_usecase_impl_test.go:107`
   asserts this). Non-retryable goes to DLQ on first delivery, so redelivery-under-same-key semantics
   differ from template's retryable-failure leg. Prefer a **retryable** failure instead: an event whose
   `Record` fails transiently is hard to stage via payload alone. Alternative staging used by template:
   `ImageID: 424242` (missing image → `FindByID` error, retryable). Storee analogue: `UserID`/`OrderID`
   referencing a missing user — does `Create` FK-fail? `notification_repository_impl.go:20-22` maps FK
   violations to 404, and whether `notifications` has FK constraints at all is unverified (§3 caveat).
   **Agent B must pick the failing leg empirically** (Q2, §7): candidates are (a) missing-user FK
   failure if FKs exist, (b) invalid-status non-retryable (assert no dedupe row under
   `order.status.send` after DLQ routing — still proves rollback, weaker redelivery leg), or
   (c) stop-the-consumer crash staging (heavier). Do not assume (a) works without checking the migration.
2. Valid redelivery executes exactly once: create the user (and order row if needed), produce the same
   key with a valid event twice; assert exactly one new `notifications` row for `(user_id, order_id)`
   and exactly one dedupe row scoped `WHERE idempotency_key = ? AND consumer_group = 'order.status.send'`.
   This is the direct analogue of template leg 2 + `54640af`.

**Leg B — `email.verification.send` (PostInsert proof).** Producer side already exists
(`test/e2etest/email_verification_test.go`, 3 tests; Mailpit capture). New assertions:

1. Handler error writes no row: produce a verification event that fails sending (e.g. unreachable SMTP
   is infra-dependent; simpler: invalid event payload failing validation in `SendEmailVerification`,
   `user_usecase_impl.go:283-287` → returned error, no insert). Assert zero rows for
   `(key, 'email.verification.send')` and **no mail captured** for that token.
2. Success writes marker, duplicate skips re-send: produce valid event twice with same key; assert
   exactly one mail in Mailpit and exactly one dedupe row under `email.verification.send`.
   (PostInsert semantics: second delivery runs handler again only if the first crashed before the
   marker; a clean duplicate still executes `handler` once per delivery because the check is
   post-success insert-no-op — template `idempotency.go:125-127` comment. So leg B2 assertion is
   "one dedupe row", and mail count may be 2 on true duplicate delivery with the **same stable
   Message-ID** (`email_sender_impl.go:50-55`, sha256 of `To+"\x00"+Token`) — Mailpit will show two
   copies with identical Message-ID. Assert on Message-ID equality, not mail count == 1, unless the
   owner wants PostInsert strengthened to pre-check. Flagged as Q4.)

Retry-group coverage: optionally repeat leg A2 against `order.status.send.retry` by producing directly
to the retry topic with the same key shape. Template e2e does not cover retry groups separately; storee
should at minimum assert the scoped rows land under the group actually exercised (the `54640af` bug was
exactly an unscoped count). Keep retry legs out of v1 unless cheap.

## 7. Risks & open questions for Agent B

- **R1 — In-tx `DBRetry` replay (accepted risk, document in code).** `NotificationRepositoryMwLogger.Create`
  wraps `DBRetry` (`notification_repository_mw_logger.go:31`) and `IdempotencyRepositoryMwLogger.InsertIfNotExists`
  wraps `DBRetry` (`idempotency_repository_mw_logger.go:31`). Inside a Postgres tx a failed statement aborts
  the tx (25P02); retrying replays on a dead tx — wasted delay, then error. Kafka retry is the real retry.
  Port template's stance: accept + comment. Do not claim tx-local retry works.
- **R2 — Ambiguous commit → retry-group duplicate.** Commit error returns error → retry group re-runs
  under a different dedupe scope → possible duplicate notification row. Bounded; log at Error
  ("commit outcome unknown", template impl). The `OnConflict` fallback (§3) may absorb it if a unique
  index exists — unverified.
- **R3 — Notifications unique index unverified.** Check `db/migrations/20261212140000_create_table_notifications.sql`
  in full. If `(user_id, order_id, type)` is not unique, duplicate rows are possible on R2 and on
  fail-open redelivery. Pre-existing; out of scope unless owner says otherwise.
- **R4 — Fail-open bare path.** Begin/insert infra error → handler runs bare on `u.DB` (no dedupe), exactly
  today's fallback (`idempotency.go` current `:24-28` analogue). Duplicate notification possible on
  redelivery. Preserved deliberately.
- **R5 — Panic rollback.** `RunDedupeTx` must defer rollback and let panics propagate (template impl
  `finished` flag pattern). `callHandler` (`consumer.go:43-51`) converts panic→error above the wrapper.
  Crash test (#3) covers the fake; real-PG test (#12) covers error/panic legs against Postgres.
- **R6 — Dead allowlist entries.** `checkrules:598-601` ES entries have no route consumer. Leave (minimal
  diff) or clean (one-line deletion, unrelated churn). Recommendation: leave; note only.
- **R7 — Mock regen scope.** `make generate` deletes `internal/mock/` wholesale. Expect diffs beyond the
  two idempotency mocks if other interfaces drifted since last generation; review the full regen diff
  before committing. `make check-codegen` (pre-push gate) must be green.

| # | Open question | Options / recommendation |
|---|---|---|
| Q1 | Batch: delete wrapper (this doc) vs parity-port `RunDedupeTxBatch`? | Recommend delete (§4). Owner may prefer parity for future-proofing; cost is dead code + 2 extra tests. |
| Q2 | E2E leg A1 failing-delivery staging (§6): missing-user FK? invalid-status DLQ? consumer-kill? | Decide empirically against real schema/infra before writing the test. Do not ship a leg that passes vacuously. |
| Q3 | Add unique index on `(user_id, order_id, type)` if absent? | Out of scope for this sync; separate migration decision. Affects R2/R3 severity only. |
| Q4 | PostInsert duplicate-delivery sends mail twice (same Message-ID) — accept, or pre-check `InsertIfNotExists` before handler in PostInsert? | Template accepts (marker is post-success only). Strengthening changes semantics (pre-insert loses the crash-loss fix). Recommend accept; assert Message-ID equality in e2e (§6 leg B2). |
| Q5 | `ctxtx.HookCount`/`TruncateHooks` unused in storee (no fan-out savepoints)? | Port full `ctxtx.go` verbatim (#23) vs trim. Recommend verbatim-full-file for sync fidelity; trim only if lint complains. |
| Q6 | `Delete` removal blast radius beyond messaging? | Verified sole non-test callers: usecase `Delete` ← `clearIdempotencyKey` only; repo `Delete` ← usecase impl only; cleaner uses `DeleteOlderThan` (`cmd/workeridempotencycleaner/main.go:61,68`). Tests referencing `Delete`: `idempotency_usecase_impl_test.go:95,106`, `idempotency_usecase_mw_logger_test.go:82`, `idempotency_test.go:42,76,98,121,142` (via mocks). All covered by #4/#15/#17. No other callers found by grep. |

## 8. Verification checklist for Agent B (apply-time)

1. `make generate` (mocks for `IdempotencyUsecase` + `IdempotencyRepository`; review full diff, R7).
2. `make check-rules` — needs: `checkTxScopedDB` green with the one-entry map (§5),
   `checkConsumerIdempotency` green with PostInsert name added and Batch name removed (§4/#25),
   decorator rule green for new `RunDedupeTx` mw-logger method (#16).
3. `make check-codegen` (pre-push gate: regenerated `internal/mock` committed-state check).
4. Unit: `go test ./internal/inbound/messaging/... ./internal/usecase/idempotencyusecase/... ./internal/usecase/notificationusecase/... ./pkg/ctx/ctxtx/...`
   (adapted crash test #3, rewritten wrapper tests #4, `RunDedupeTx` contract tests #15, mw tests #17,
   all 11 existing notification tests unchanged #21).
5. Integration: `PROBE_PG=1 go test ./internal/usecase/idempotencyusecase/ -run TestRunDedupeTx_RealPostgresRollbackInvisibility`
   (needs `make docker-compose-up && make migrate`), adapted fixtures (#12).
6. E2E: new `idempotency_tx_test.go` legs A+B (§6) under `make go-e2e-test` (needs infra + `make run-all`).
7. Confirm untouched: order/payment/stock (`37c200a`) files, `cmd/workeridempotencycleaner`, schema (no migration).

## Agent B review

Verified against storee code at `c940b01` and template `f2792fa`/`54640af` (+ template
decision §7). **Verdict: adopt A's plan (Single=tx, Email=PostInsert, skip Batch,
delete dead Batch wrapper, `Record`-only conversion) with revisions R1–R7 below.**
One load-bearing factual error: the notifications unique index and FKs **do exist**
(A marked them unverified) — this downgrades A's R2/R3/Q3 and makes E2E leg A1(a)
viable as written.

### Claim-by-claim verdicts

- **Layering / `ctxtx` / decorator — CORRECT.** `pkg/ctx/ctxtx` is legal: inbound
  forbids only `internal/outbound` (`scripts/checkrules/main.go:1378`), usecase
  forbids `internal/inbound` (`:1379`); `pkg/**` is outside `internalLayerOf`.
  Storee precedent `pkg/ctx/ctxuserauth/ctxuserauth.go` exists. Inbound calls
  `RunDedupeTx` on the usecase interface (`idempotency.go:6` imports only the
  usecase) — never `ctxtx`, never outbound. `RunDedupeTx` **must** get an
  `_mw_logger` method: usecase rule `needsRetry:false` (`checkrules:157`-area,
  `decoratorBodyMarkers` retry `onlyRetry:true` at `:247`) requires
  `telemetry.Start`/`RecordError`/`logkit.LogMw` but **exempts** `retrykit.` —
  A's #16 is right, retrying inside the tx would be wrong anyway. DI needs no
  change: `usecase_dependency_injection.go:56-57` already decorates the usecase.
- **`Record` tx usage — CORRECT on code, WRONG caveat.** Bare `u.DB` is exactly
  `notification_usecase_impl.go:36`, the only `u.DB` in `Record` (`:21-40`);
  repo sig `notification_repository.go:15`, impl passes the same `db` to the
  `RowsAffected==0` fallback (`notification_repository_impl.go:18,28`). Callers:
  `order_status_consumer.go:36` + decorator `notification_usecase_mw_logger.go:28`
  (+ tests); no HTTP caller (grep `internal/inbound/http/` — controller never
  calls `Record`), so `ctxtx.DB` fallback only serves unit tests/fail-open. ✔
  **Correction:** `db/migrations/20261212140000_create_table_notifications.sql:13`
  has `unique (user_id, order_id, type)` and FKs at `:5-6`
  (`references users/orders`). A read only the index lines `:15,17` and missed
  `:13`. `OnConflict{DoNothing}` fallback therefore **does** fire; duplicate
  rows on R2/fail-open redelivery are absorbed by the constraint. A's §3 caveat,
  R2, R3, Q3 must be rewritten: risk is duplicate *processing*, not duplicate rows.
- **Retry routes / group scope — CORRECT.** Same handler method wired twice:
  `route_messaging.go:19-20` vs `:26-27` (email), `:33-34` vs `:40-41`
  (order-status), groups `consumergroup.go:4-7`. PK `(idempotency_key,
  consumer_group)`: `message_idempotency.go:10-11` +
  `20261128090000_...sql` PK alter. `produceToRetry` (`consumer.go:151-170`)
  preserves `x-idempotency-key` (filters only `x-retry-count`) — verified in storee.
- **`RunDedupeTx` fail-open semantics — CORRECT.** Template impl (`f2792fa`):
  begin/insert error → rollback + bare `fn(ctx)`; duplicate → `(true,nil)` +
  deferred rollback; fn error → wrapped return (rollback); commit error →
  Error log "commit outcome unknown" + wrapped return; success → hooks drained
  post-commit, hook errors never returned. A's §2#14/#16 paraphrase matches.
  Panic: deferred rollback via `finished` flag, panic propagates to storee
  `callHandler` recovery (`consumer.go:43-51`, panic→non-retryable). ✔
- **Batch skip + wrapper deletion — CORRECT.** Verified by full read of
  `route_messaging.go` (43 lines, no batch) and grep: `IdempotencyHandlerBatch`
  callers = only its tests (`idempotency_test.go:127,147`); `ConsumeEventBatch`
  = loop defs (`consumer.go:193,201`) + raw-handler tests
  (`consumer_publish_failure_test.go:225,243,271`) which survive wrapper deletion.
  Deleting the wrapper also removes its `clearIdempotencyKey` dependency
  (`idempotency.go:104-115`). `checkrules` change in #25 is required and sufficient.
- **Stock/order/payment untouched — CORRECT, one omission.** `37c200a` touched
  `Record` only via the `cancelled` case (`notification_usecase_impl.go:50-51`)
  and the dto `oneof` (`notification_dto.go:20`); A's one-line `Record:36`
  change does not overlap. **Omitted by A:** `paymentusecase` already does
  same-tx dedupe — `payment_usecase_impl.go:105` inserts via
  `IdempotencyRepository.InsertIfNotExists(ctx, tx, ...)` inside `u.DB.Transaction`
  (`:95`). Untouched by this plan and unaffected by `Delete` removal (Insert only),
  but it is a second live caller of the repo interface A never listed (§7 Q6
  evidence incomplete — see R4).
- **Cleaner unchanged — CORRECT.** `cmd/workeridempotencycleaner/main.go:61,68`
  `DeleteOlderThan(ctx, 7*24*time.Hour)`; `Delete` removal does not touch it.
- **Email PostInsert — CORRECT.** Stable Message-ID verified:
  `email_sender_impl.go:28` header, `:50-55` `sha256(To+"\x00"+Token)`. Template
  PostInsert: handler runs first, error → no row, success → autocommit marker,
  duplicate insert is a no-op (handler still re-runs per delivery) — A's §6 leg
  B2 warning (assert Message-ID equality, not mail count == 1) is right; Mailpit
  does not dedupe, providers may. Crash-after-send re-send is benign (same link).
- **`checkTxScopedDB` scope — CORRECT.** Template `funcSpan` matches
  `") "+name+"("` on a `func `-prefixed line: storee
  `func (u *NotificationUsecaseImpl) Record(` (`:21`) matches; span ends at the
  next top-level func (`notificationText`, `:42`). Stripping
  `ctxtx.DB(ctx, u.DB)` then banning `u.DB` hits only line `:36`; `List:81,90`,
  `UnreadCount:118`, `MarkRead:133`, `MarkAllRead:149` stay bare. Template map
  (6 methods/3 files, `f2792fa` checkrules diff) does not transfer — A's
  one-entry map is the right adaptation. `isIdempotencyWrapperName`
  (`checkrules:722-724`) extension with PostInsert is required. ✔
- **`Delete` removal — CORRECT conclusion, evidence gap.** Verified: usecase
  `Delete` sole non-test caller `clearIdempotencyKey` (`idempotency.go:61`,
  used at `:49,109`); repo `Delete` sole caller `idempotency_usecase_impl.go:21`;
  mocks carry `Delete` at `MockRepositoryIdempotency.go:95` /
  `MockUsecaseIdempotency.go:88` → `make generate` required (A #6/#7 ✔).
  Column import in repo impl is used only by `Delete` (`:36-37`) — A #9 ✔.
  **Gap:** A grepped `.Delete(`; must also grep `DeleteFunc` repo-wide (payment
  tests use the repo mock) before regen — see R4.
- **E2E plan — RIGHT shape, WRONG premises (fixable).** No keyed-produce helper
  in storee e2e (grep: no `ProduceSync`/`produceWithKey`; only
  `ClearMessageIdempotency`, `helper_test.go:190-191`) — A ✔, helper must be added.
  Email e2e exists (`email_verification_test.go:15,37,44` + Mailpit helpers) ✔.
  But A's Q2 staging doubt is resolved by corrected facts: FKs exist, missing
  user/order → `23503` → `isForeignKeyViolation` (`product_repository_impl.go:20-21`)
  → `Create` maps to 404 (`notification_repository_impl.go:20-22`), **not**
  `WrapNonRetryable` → retryable failure inside tx → rollback. Leg A1(a) works.
  Caveat A missed: with the unique index, leg A2's "exactly 1 notification" is
  guaranteed even fail-open — the **scoped dedupe-row count** is the load-bearing
  assertion (the `54640af` lesson), not the notification count.

### Required revisions (priority order)

- **R1 (doc correctness, blocker):** Rewrite §3 caveat + §7 R2/R3 + Q3: unique
  `(user_id, order_id, type)` exists (`20261212140000...sql:13`), FKs `:5-6`.
  Delete Q3; downgrade R2 to duplicate-processing-only.
- **R2 (E2E A1):** Adopt staging (a) missing-user/order FK failure (retryable,
  rollback-provable); drop (b) as primary (keep only as DLQ-path extra if wanted).
  Sequence: produce bad-user event → assert no notification + no dedupe row under
  `order.status.send` → create user+order → re-produce same key → assert exactly
  1 notification **and** 1 scoped dedupe row. Poll with timeout; the failed
  delivery also lands in the retry group — scope every count by `consumer_group`.
- **R3 (integration test #12, blocker at apply time):** Template fixture
  `AutoMigrate(&entity.Notification{})` will fail in storee — notifications FK
  to `users`/`orders`. Port against the **migrated** schema (`make migrate`)
  with seeded minimal user+order rows (cleanup after), or AutoMigrate the FK
  chain. Verify empirically before writing the test; do not copy the template
  `AutoMigrate` line.
- **R4 (Delete blast radius):** Before removal, grep `DeleteFunc` across
  `internal/` + `test/` (incl. `paymentusecase` tests, which mock
  `IdempotencyRepository`); record `payment_usecase_impl.go:105` as a live
  Insert-only caller in §7 Q6. Then `make generate` + review full mock diff.
- **R5 (E2E completeness):** Add the cheap retry-group leg A-retry (produce
  directly to `order.status.send.retry`): assert dedupe row under
  `order.status.send.retry` only. For leg B1 assert zero rows under **both**
  email groups (retry PostInsert also runs and fails validation —
  `SendEmailVerification` error is 400, not non-retryable, `user_usecase_impl.go:283-287`).
- **R6 (apply-time check):** Confirm `errkit.AddFuncName` in `RunDedupeTx`
  preserves `WrapNonRetryable` (Record invalid status → DLQ, not retry loop);
  add one unit assertion. Template relies on it; storee must not assume.
- **R7 (minor):** State explicitly that DI is untouched
  (`usecase_dependency_injection.go:56-57` auto-decorates `RunDedupeTx`) and
  that `Record` has no reads, so template §7 R4 (replace *every* `u.DB` in
  scoped methods) is satisfied by construction.
