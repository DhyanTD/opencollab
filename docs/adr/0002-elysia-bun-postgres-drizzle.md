# Run the API on Bun with Elysia and use Drizzle for PostgreSQL

On 30 December 2026 Dhyan chose Elysia on Bun for the API and Drizzle for PostgreSQL. This supersedes the Express baseline in the [product plan](../plan/OPENCONNECT_PLAN.md). The repository has no existing API to migrate, so the first transport test can exercise the chosen runtime directly.

## Consequences

Keep the Go bridge independent of the TypeScript stack. Prove that the bridge can send one event to Elysia, lose its acknowledgement and reconnect without a second state change. Repeat the test after a server restart once PostgreSQL stores the event and its effects in one transaction.
