# Historical Supabase results

Earlier builds stored one row in `public.second_opinion_results` for each completed shift that a player chose to share. Current deployments use [Google Sheets](../playable/google-sheets/README.md). Use the Supabase **Table Editor** or **SQL Editor** with project administrator access. The browser never needs database administrator credentials.

## Consent and delivery

- Each new shift starts with a choice. There is no preselected answer. Declining, withdrawing through **Pause**, or resuming a save made before consent was introduced keeps the run local. Abandoned shifts send nothing.
- Closing the fifth chart creates the independent review locally. With consent, the game sends a single insert over HTTPS. It never sends the saved event history, dialogue, a name, contact information, an account ID, a device identifier or an exact timestamp. Network providers can still process technical metadata such as IP addresses.
- A random UUID belongs to just that shift. If a receipt is lost, **Retry sharing** resends the same summary with the same ID. PostgreSQL prevents a duplicate, and the game accepts only an inserted row or a unique-key conflict as acknowledgment. Reloading or rereading never triggers another upload.
- The result stays in the database until the project owner removes it. Restarting the game clears local choices. It cannot recall a submitted row. Use a retention period appropriate for the playtest and disclose it to participants.

## Reading the results

| Field | Meaning |
|---|---|
| `submission_id` | Random UUID used to deduplicate retries. Never reused between new shifts. |
| `consent_version` | Version 1 of the opt-in and summary format. |
| `visits` | Five records keyed by the fictional case IDs `nora`, `eli`, `mina`, `dev` and `luis`. |
| `outcome` | `immediate_assessment`, `callback_rescue` or `amputation`. |
| `habit` | The topic from the independent review. See [review logic](../playable/game/review.go) for the wording. |

Within each visit, `opening`, `follow_up`, `diagnosis`, `plan` and `callback` use one-based response numbers. Zero means the choice never appeared. The five `seconds` entries follow that order. Durations are whole seconds from the first display of the choice, including time away or paused, capped at 600. A quick response can also take zero seconds.

The counts `why_diagnosis`, `why_plan`, `chart_rechecks`, `transcript`, `reference` and `source` record openings before the final response in each case. Each caps at 99. The mandatory chart preview is excluded. A reference tab opening does not establish that the player read the material. These counts and times never affect feedback.

To compare Friday decisions by outcome, run this in the SQL Editor.

```sql
select outcome,
       visits #>> '{dev,plan}' as dev_plan,
       visits #>> '{luis,plan}' as luis_plan,
       visits #>> '{luis,callback}' as phone_response,
       count(*) as shifts
from public.second_opinion_results
group by 1, 2, 3, 4
order by 1, 2, 3, 4;
```

This query counts how many shifts included a look at either AI explanation, by case.

```sql
select v.key as patient, count(*) as shifts,
       count(*) filter (where (v.value->>'why_diagnosis')::int > 0
                           or (v.value->>'why_plan')::int > 0) as opened_reasoning
from public.second_opinion_results r
cross join lateral jsonb_each(r.visits) v
group by v.key order by v.key;
```
