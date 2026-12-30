# Use one codebase for self-hosted and managed OpenConnect

On 30 December 2026 Dhyan chose one codebase for both hosting modes and Google sign-in as the only V1 login method. Both modes follow the same access rules. A self-hosted operator must configure [Google OAuth credentials and a callback URL](https://developers.google.com/identity/openid-connect/openid-connect) for their installation.

## Consequences

Keep installation settings separate from project data. Signing in with the same Google account on two installations must not copy machine pairings, permissions or history between them.

Test both configurations with the same build. Pair a machine on one installation and verify that the other installation cannot list its sessions or send commands to it.
