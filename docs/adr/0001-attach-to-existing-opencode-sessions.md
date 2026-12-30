# Attach to existing OpenCode sessions first

On 30 December 2026 we chose to support developers who start work in OpenCode before opening OpenConnect. The bridge attaches to existing sessions where supported and offers a managed launch as a separate choice. A managed launch gives the bridge more control over startup, but a new conversation cannot stand in for the one the developer selected.

## Consequences

The bridge and dashboard must distinguish session origin from supported actions. Test two sessions with the same title in one project, one attached and one managed. If the attached session loses control support, the dashboard must explain the limitation and leave both sessions intact.
