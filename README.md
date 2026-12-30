# OpenConnect

The first working connection tests how a Go bridge reports a run to an Elysia receiver. The test uses a synthetic session and an in-memory receiver on loopback.

See the [setup and replay checks](documentation/transport.md) and the [implementation plan](docs/plan/IMPLEMENTATION_PLAN.md).

## Local development

Run these commands at the repository root with pnpm 9.0.0, Bun 1.5.0, Go 1.26.2 or newer and Node.js 20.9 or newer. Use Node.js 22 or newer if you enforce dependency engine requirements.

```sh
pnpm install --frozen-lockfile
pnpm test
pnpm test:transport
pnpm check-types
pnpm lint
pnpm build
```

Run `pnpm --filter web dev` for the Next.js starter. The transport test starts and stops its own API process and bridge. It needs no database, provider CLI or login.

## Repository layout

| Path | Purpose |
| --- | --- |
| `apps/api` | Elysia WebSocket receiver on Bun |
| `apps/web` | Next.js starter |
| `services/bridge` | Independent Go module |
| `packages/event-schema` | Event validator and shared fixtures |
| `packages/ui` | Shared React components |
| `packages/eslint-config`, `packages/typescript-config` | Workspace tooling |

### Remote Caching

> [!TIP]
> Vercel Remote Cache is free for all plans. Get started today at [vercel.com](https://vercel.com/signup?utm_source=remote-cache-sdk&utm_campaign=free_remote_cache).

Turborepo can use a technique known as [Remote Caching](https://turborepo.dev/docs/core-concepts/remote-caching) to share cache artifacts across machines, enabling you to share build caches with your team and CI/CD pipelines.

By default, Turborepo will cache locally. To enable Remote Caching you will need an account with Vercel. If you don't have an account you can [create one](https://vercel.com/signup?utm_source=turborepo-examples), then enter the following commands:

With [global `turbo`](https://turborepo.dev/docs/getting-started/installation#global-installation) installed (recommended):

```sh
turbo login
```

Without global `turbo`, use your package manager:

```sh
npx turbo login
pnpm exec turbo login
```

This will authenticate the Turborepo CLI with your [Vercel account](https://vercel.com/docs/concepts/personal-accounts/overview).

Next, you can link your Turborepo to your Remote Cache by running the following command from the root of your Turborepo:

With [global `turbo`](https://turborepo.dev/docs/getting-started/installation#global-installation) installed:

```sh
turbo link
```

Without global `turbo`:

```sh
npx turbo link
pnpm exec turbo link
```

## Useful Links

Learn more about the power of Turborepo:

- [Tasks](https://turborepo.dev/docs/crafting-your-repository/running-tasks)
- [Caching](https://turborepo.dev/docs/crafting-your-repository/caching)
- [Remote Caching](https://turborepo.dev/docs/core-concepts/remote-caching)
- [Filtering](https://turborepo.dev/docs/crafting-your-repository/running-tasks#using-filters)
- [Configuration Options](https://turborepo.dev/docs/reference/configuration)
- [CLI Usage](https://turborepo.dev/docs/reference/command-line-reference)
