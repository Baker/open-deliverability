## Summary

(Same as GitHub PR — update **Head** and screenshot pins when pushing.)

## How it works (round 2 additions)

- **Episode-announced model:** `listing_alert_deliveries.announced_listing_event_id` (migration `000029`) points at the listing event actually emailed for the open episode. Delists (in scope, closing out-of-scope, or post-cooldown **Now clear**) send only when that episode was announced. Clearing after a confirmed delist email nulls the pointer so silent out-of-scope relist/delist cycles never resurrect **Now clear**.
- **Announced without a full aggregate:** Before suppressing a delist-only bucket, `listingEpisodeAnnounced` is true when the aggregate row carries `announced_listing_event_id` **or** any listing event in the current open span has a per-recipient `sent_at` (partial recipient failure or crash after send). After the first successful recipient send for a listing, the aggregate row records `announced_listing_event_id` with **no** `delivered_at` cooldown until all recipients finish (final upsert on full delivery still sets `delivered_at` and never records `clear` before a confirmed delist).
- **Scope reconcile:** `syncListingAlertDeliveryForScopeSuppressed` updates `last_state` only when the row already has an announced episode; it never fabricates announcement for suppressed out-of-scope listings.

## Test plan (round 2)

```bash
go test ./tests/feature -run 'TestListingAlertScopeReAddAfterOOSSilentListingNoSecondNowClear|TestListingAlertScopeWidenToAllSilentOOSEpisodeNoDelistEmail|TestListingAlertScopeAddToGroupSilentOOSEpisodeNoDelistEmail|TestListingAlertScopeEmptySelectedToAllSilentOOSEpisodeNoDelistEmail' -count=1
go test ./actions -run 'TestListingAlertPartialRecipientThenConfirmedDelistEmail|TestListingAlertRecipientSentWithoutAggregateStillDelists|TestSplitScopeSkipped|TestPlanListingAlertBucketUnannouncedDelistSuppressed|TestSyncListingAlertDeliveryForScopeSuppressed' -count=1
go test ./tests/database -run TestMigration027 -count=1
```