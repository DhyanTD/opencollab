# Discover projects within approved roots on each machine

On 30 December 2026 Dhyan chose local approval of parent directories so a developer can start sessions from a phone without registering every project separately. V1 allows one paired machine per owner. Keep machine identity in every project binding so V2 can support identical directory names on multiple machines.

## Consequences

The bridge resolves a project locally and rechecks its location before starting a session. Discovery gives the owner no standing approval for tools. The owner may approve one pending operation or deny it, and local restrictions still apply.

Test two sibling projects and a link to a directory outside the approved root. A remote launch must stay in the selected project even if a directory changes after discovery. Repeat a permission request with a new request ID and verify that the previous approval has no effect.
