# Retain filtered conversation history

On 30 December 2026 Dhyan chose to keep filtered history until manual deletion by default. A project can override that default with a shorter retention period. The owner can read saved context while the laptop is offline, and the server can read that text in both hosting modes.

## Consequences

Filter provider output on the bridge before upload. Apply the same content rules to stored copies of phone replies and prompts. Keep conversation text out of operational logs and push notifications.

Test with a synthetic secret and a harmless sentence. The secret must never enter stored history. Advance the clock beyond a second project's expiry date and verify that only the default project still shows the sentence.

Delete the saved sentence while the bridge is offline. After reconnect, replay the original event and refresh the session snapshot. Neither operation may restore the deleted text. Check the same behavior after automatic expiry.
