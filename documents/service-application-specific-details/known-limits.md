# plora-id: known limits

Limits of Plora ID that users, apps and operators run into. Back to the
[details index](service-application-specific-details-root.md).

- **Codes:** 6 digits, valid 15 minutes, only in the browser that asked. At most 2 code emails per address in any
  10 minutes (and 5 at once / 2 per 10 minutes per IP address), and 5 wrong codes per browser. These counts are
  kept in memory, so they reset when the server restarts.
- **One instance per database:** Pocket ID allows one running instance per database. A killed instance leaves its
  registration behind, and the next start fails with "there's already one instance of Pocket ID running" for about
  two minutes. So local runs and deploys always stop it gracefully, and the local package and container modes never
  run at the same time.
- **Admin account:** the first one on the deployed service was created on 2026-12-01. Create another when needed
  with `pocket-id one-time-access-token <username>`, or through the API. A fresh local database has none.
