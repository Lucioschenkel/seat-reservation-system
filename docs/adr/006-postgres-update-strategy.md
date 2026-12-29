# ADR-006: Postgres update strategy

- Status: accepted
- Date: 2026-12-27

## Context

The `seat-reservation-system` project needs to pick a strategy for atomic database writes on the seats table, to ensure consistency when multiple users are trying to book the same seat(s).

The system is designed to handle 10,000 buyers trying to book 500 seats. This means several requests trying to book the same seat, possibly at the same time. Even under heavy load, the system must ensure no seat is sold twice, and a single user may purchase more than one seat. Note that this means transactions must ensure all-or-nothing: no partial orders. On top of that, there's a delay between the user seeing a seat and attempting to book it, and it may not be available by then.

Finally, since the `p95` will be a key Service Level Objective (SLO), time spent waiting matters. Nielsen suggests that 0.1s feels instant and 1s keeps the user flow. The provisional p95 latency target is therefore set at 1s for whole round trip (from client, to server, back to client) at this point, subject to review once performance tests have been recorded. Client-rendering performance and potential improvements to client-side UX will be a subject of a subsequent ADR.

Note that the `p95` latency target above is for a `POST` request to `/holds`, not for reads.

## Options

1. `SELECT ... FOR UPDATE`: whoever obtains a lock first gets to hold it until the transaction is committed, but another process trying to book the same seat hangs which requires setting `lock_timeout` to prevent stalling forever. There's a round trip back to the app after the read step, which adds latency.
2. Conditional `UPDATE` checking `status`: No separate read (`SELECT`) step, the number of affected rows indicates whether you got the seat (`1`) or not (`0`). Still acquires a lock, but with one less round trip back to the application compared with option 1. A request asking for multiple seats must have its equivalent transaction rolled back if affected rows < requested seats.
3. Conditional `UPDATE` checking `version` (optimistic): The client sends the `version` field as part of the payload. If it moved on the backend, the query is rejected (`version` was updated by another write). The cost is false conflicts which must be retried on the client.
4. `SERIALIZABLE` isolation, letting Postgres detect conflicts, with retries on `40001`: Allows writing easy-to-read read-check-write style-code, and Postgres detects conflicts and rejects one of the transactions with `40001`, and then the whole transaction must be retried. The downside is retries piling up when the load is high, particularly for a "hot" seat.

## Decision

All of the aforementioned options are valid with regards to consistency: a seat can't be booked twice, but they're not equivalent in terms of latency and end user experience. For instance, option 1 acquires a lock that lasts longer due to the extra round trip back to the app after the read, and a second writer's transaction hangs while the first transaction is pending. Option 2 improves that a little by only holding a lock for one less round trip. Option 3 takes a different approach: by using a separate database field to identify conflicts: if the data has moved in the backend since the client "saw" the seat (i.e. GET /seats), the query affects `0` rows (Postgres recomputes the `WHERE` clause when a concurrent transaction is committed). This is generally useful for a request to update an entire record, which is not the case here: clients are asking whether the seat is `available`. Option 4 on the other hand has the side effect of retries (on `40001`) piling up, precisely when the server is under pressure.

Given the options at hand, I chose 2, for the following reasons:

- No separate read (`SELECT`) step, when compared with option 1;
- No need for an additional database field in the query (useful when overwriting entire rows), we only care about a seat's availability;
- No retries piling up on the backend when the system is under heavy load.

To prevent deadlocks, a subquery must be used to select the seats from a user's request within a single statement, ordered by `id` (i.e. `WITH ... AS ... ORDER BY id FOR UPDATE ... UPDATE ... WHERE ...`).

In terms of a `lock_timeout` value, and considering the provisional `p95` latency target of 1s, I chose 100ms. That leaves plenty of headroom for the network round trip and application logic to still complete within the budget. This is subject to revision once performance test results become available. The `lock_timeout` should be set in the hold transaction with `SET LOCAL`.

Finally, for failed requests (unable to book seats) I chose to return a status code of `409` (conflict, see: [MDN Reference](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/409)) and a `problem+json` problem details object following [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html).

The same response format should be used for other REST APIs according to their needs, though that might be subject to a subsequent ADR.

For requests that fail to process a transaction due to a `lock_timeout`, the backend should return a `503` status code with a `Retry-After` response header. The `problem+json` response object should not convey sensitive system information (e.g. failed to complete transaction in Postgres database using `lock_timeout` for query ...).

> [!NOTE]
> A database constraint will enforce one active hold per seat as a last line of defense; this is the subject of [#11](https://github.com/Lucioschenkel/seat-reservation-system/issues/11).

## Consequences

- To ensure all-or-nothing booking, a request whose transaction updates fewer rows than the number of requested seats must be rolled back.
- A `409` should never be retried on the client (the selection can't be booked). `503`s may be retried after `Retry-After` seconds, and this is safe because each request gets an Idempotency-Key (which the client must re-use).
- Under heavy load, users may see a `503` instead of waiting (accepted trade-off).

## Results and Lessons Learned

- With a `SELECT ... FOR UPDATE` and `UPDATE ... WHERE status = 'available' AND id=...`, a second, concurrent writer stalls for as long as the lock-owning transaction is running (before it's either committed or rolled back), unless `lock_timeout` is set to a value other than `0`.
- Two concurrent requests with overlapping seats may cause a deadlock. Postgres handles that by performing a rollback of one transaction (you can't control which transaction is aborted) and returning `40P01`. Importantly, Postgres only checks for dead locks after `deadlock_timeout` (1s by default) which adds up to the service's `p95`. Locking the seats ordered by their ids fixes this.
- With the chosen option (option 2), a subquery must be used to return the list of seats in the request body with `ORDER BY id` to prevent a deadlock.
- For multi-seat orders, rollback the transaction if the number of affected rows is less than the number of requested seats to ensure all-or-nothing booking.
